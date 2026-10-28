// tags.go implements the Tag operations of P-23 on the tags and
// tag_incompatibilities tables: the list in name order, the create, the merge
// and the delete that removes the Tag from every Task without bumping it.
package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
)

// tagNameMaxLength is the P-23 limit of a Tag name, counted in Unicode code
// points after trimming (data-model.md Conventions).
const tagNameMaxLength = 40

// ListTags answers GET /api/v1/tags (P-23): every Tag in name order (name_key,
// then id) with its Task count and its incompatible Tags; an Instance without a
// Tag answers `[]`, never `null` (A-7). Each Tag carries the number of Day rules
// that give it (P-24) and whether the Cycle mapping uses it (P-29).
func (s *Server) ListTags(ctx context.Context, _ apigen.ListTagsRequestObject) (apigen.ListTagsResponseObject, error) {
	rows, err := s.q.ListTags(ctx)
	if err != nil {
		return nil, s.tagsError(ctx, err)
	}

	pairs, err := s.q.ListTagIncompatibilities(ctx)
	if err != nil {
		return nil, s.tagsError(ctx, err)
	}

	// The pairs come ordered by Tag, then by the name order of the listed Tag,
	// so appending keeps each list in name order.
	incompatible := make(map[int64][]int64)

	for _, pair := range pairs {
		incompatible[pair.TagID] = append(incompatible[pair.TagID], pair.IncompatibleTagID)
	}

	tags := make([]apigen.Tag, 0, len(rows))

	for _, row := range rows {
		tags = append(tags, toAPITag(store.Tag{
			ID:                row.ID,
			Name:              row.Name,
			NameKey:           row.NameKey,
			DefaultImportance: row.DefaultImportance,
			CreatedAt:         row.CreatedAt,
			UpdatedAt:         row.UpdatedAt,
		}, row.TaskCount, row.DayRuleCount, row.UsedByCycle != 0, incompatible[row.ID]))
	}

	return apigen.ListTags200JSONResponse(tags), nil
}

// CreateTag answers POST /api/v1/tags (P-23). The checks keep the order of the
// task contract: the fields (400), the unknown incompatible Tags (404) and the
// name (409 `name_taken`). The row and its incompatible list are one
// transaction (A-6).
func (s *Server) CreateTag(ctx context.Context, request apigen.CreateTagRequestObject) (apigen.CreateTagResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	name := strings.TrimSpace(body.Name)

	var defaultImportance sql.NullString

	if body.DefaultImportance != nil {
		defaultImportance = sql.NullString{String: string(*body.DefaultImportance), Valid: true}
	}

	var incompatible []int64

	if body.IncompatibleTagIds != nil {
		incompatible = *body.IncompatibleTagIds
	}

	fields := make(map[string]apigen.FieldCode)

	checkTagName(&name, fields)
	checkImportance("defaultImportance", defaultImportance, fields)
	checkIDList("incompatibleTagIds", incompatible, 0, fields)

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	now := s.clock.Now().UnixMilli()

	var tag apigen.Tag

	err := s.inTx(ctx, func(q *store.Queries) error {
		if err := requireTags(ctx, q, incompatible); err != nil {
			return err
		}

		if err := checkTagNameFree(ctx, q, projectNameKey(name), 0); err != nil {
			return err
		}

		row, err := q.InsertTag(ctx, store.InsertTagParams{
			Name:              name,
			NameKey:           projectNameKey(name),
			DefaultImportance: defaultImportance,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
		if err != nil {
			return err
		}

		if err := writeIncompatibilities(ctx, q, row.ID, incompatible); err != nil {
			return err
		}

		tag, err = tagView(ctx, q, row)

		return err
	})
	if err != nil {
		return nil, s.tagsError(ctx, err)
	}

	return apigen.CreateTag201JSONResponse(tag), nil
}

// UpdateTag answers PATCH /api/v1/tags/{tagId} (P-23): a merge of the fields the
// body carries (A-7). The checks keep the order of the task contract: the path
// Tag (404), the fields (400), the unknown incompatible Tags (404) and the name
// (409 `name_taken`; a change of the case of its own name is allowed). A body
// that changes nothing writes nothing. The row and the replaced incompatible
// list are one transaction (A-6), which also deletes the Conflicts that end
// with the change (P-29).
func (s *Server) UpdateTag(ctx context.Context, request apigen.UpdateTagRequestObject) (apigen.UpdateTagResponseObject, error) {
	var patch apigen.TagPatch

	if request.Body != nil {
		patch = *request.Body
	}

	now := s.clock.Now().UnixMilli()

	var tag apigen.Tag

	err := s.inTxEndingConflicts(ctx, now, func(q *store.Queries) error {
		row, err := q.GetTag(ctx, request.TagId)
		if err != nil {
			return err
		}

		name := row.Name

		if patch.Name != nil {
			name = strings.TrimSpace(*patch.Name)
		}

		defaultImportance := row.DefaultImportance

		if patch.DefaultImportance.IsSpecified() {
			defaultImportance = sql.NullString{}

			if !patch.DefaultImportance.IsNull() {
				defaultImportance = sql.NullString{String: patch.DefaultImportance.MustGet(), Valid: true}
			}
		}

		fields := make(map[string]apigen.FieldCode)

		if patch.Name != nil {
			checkTagName(&name, fields)
		}

		checkImportance("defaultImportance", defaultImportance, fields)

		if patch.IncompatibleTagIds != nil {
			checkIDList("incompatibleTagIds", *patch.IncompatibleTagIds, row.ID, fields)
		}

		if len(fields) > 0 {
			return Validation(fields)
		}

		listChanged := false

		if patch.IncompatibleTagIds != nil {
			if err := requireTags(ctx, q, *patch.IncompatibleTagIds); err != nil {
				return err
			}

			stored, err := q.ListTagIncompatibleIDs(ctx, row.ID)
			if err != nil {
				return err
			}

			listChanged = !sameIDSet(stored, *patch.IncompatibleTagIds)
		}

		nameKey := projectNameKey(name)

		if nameKey != row.NameKey {
			if err := checkTagNameFree(ctx, q, nameKey, row.ID); err != nil {
				return err
			}
		}

		if name != row.Name || defaultImportance != row.DefaultImportance || listChanged {
			row, err = q.UpdateTag(ctx, store.UpdateTagParams{
				Name:              name,
				NameKey:           nameKey,
				DefaultImportance: defaultImportance,
				UpdatedAt:         now,
				ID:                row.ID,
			})
			if err != nil {
				return err
			}
		}

		if listChanged {
			if err := q.DeleteTagIncompatibilities(ctx, row.ID); err != nil {
				return err
			}

			if err := writeIncompatibilities(ctx, q, row.ID, *patch.IncompatibleTagIds); err != nil {
				return err
			}
		}

		tag, err = tagView(ctx, q, row)

		return err
	})
	if err != nil {
		return nil, s.tagsError(ctx, err)
	}

	return apigen.UpdateTag200JSONResponse(tag), nil
}

// DeleteTag answers DELETE /api/v1/tags/{tagId} (P-23) with 204. The cascades
// of 00010 remove the Tag from every Task, Archived ones included, and from both
// sides of every incompatible list, and the cascade of 00011 deletes the Day
// rules that give the Tag (P-23, P-24); the SET NULL of 00016 clears it from the
// Cycle mapping (P-29). No Task changes its `version` or `updated_at`
// (data-model.md, Planned changes). The Conflicts that end with the Tag are
// deleted in the same transaction (P-29).
func (s *Server) DeleteTag(ctx context.Context, request apigen.DeleteTagRequestObject) (apigen.DeleteTagResponseObject, error) {
	err := s.inTxEndingConflicts(ctx, s.clock.Now().UnixMilli(), func(q *store.Queries) error {
		deleted, err := q.DeleteTag(ctx, request.TagId)
		if err != nil {
			return err
		}

		if deleted == 0 {
			return NotFound()
		}

		return nil
	})
	if err != nil {
		return nil, s.tagsError(ctx, err)
	}

	return apigen.DeleteTag204Response{}, nil
}

// tagView reads the derived values of one Tag row (its Task count, its Day
// rule count, its use by the Cycle mapping and its incompatible Tags in name
// order) and maps it to the Tag schema.
func tagView(ctx context.Context, q *store.Queries, row store.Tag) (apigen.Tag, error) {
	count, err := q.GetTagTaskCount(ctx, row.ID)
	if err != nil {
		return apigen.Tag{}, err
	}

	dayRules, err := q.GetTagDayRuleCount(ctx, row.ID)
	if err != nil {
		return apigen.Tag{}, err
	}

	usedByCycle, err := q.GetTagUsedByCycle(ctx, row.ID)
	if err != nil {
		return apigen.Tag{}, err
	}

	incompatible, err := q.ListTagIncompatibleIDs(ctx, row.ID)
	if err != nil {
		return apigen.Tag{}, err
	}

	return toAPITag(row, count, dayRules, usedByCycle != 0, incompatible), nil
}

// toAPITag maps one Tag row and its derived values to the Tag schema (A-7):
// `defaultImportance` is `null` for none and `incompatibleTagIds` is `[]`, never
// `null`. `usedByCycle` is always sent (P-23 phase D: the stored mapping,
// whatever the switch).
func toAPITag(row store.Tag, taskCount, dayRuleCount int64, usedByCycle bool, incompatible []int64) apigen.Tag {
	ids := make([]int64, 0, len(incompatible))
	ids = append(ids, incompatible...)

	var defaultImportance *apigen.Importance

	if row.DefaultImportance.Valid {
		value := apigen.Importance(row.DefaultImportance.String)
		defaultImportance = &value
	}

	return apigen.Tag{
		Id:                 row.ID,
		Name:               row.Name,
		DefaultImportance:  defaultImportance,
		IncompatibleTagIds: ids,
		TaskCount:          int32(taskCount),
		DayRuleCount:       int32(dayRuleCount),
		UsedByCycle:        usedByCycle,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

// checkTagName adds the field error of a trimmed Tag name (P-23): 0 code points
// is `required`, more than 40 is `too_long`.
func checkTagName(name *string, fields map[string]apigen.FieldCode) {
	switch count := utf8.RuneCountInString(*name); {
	case count == 0:
		fields["name"] = apigen.FieldCodeRequired
	case count > tagNameMaxLength:
		fields["name"] = apigen.FieldCodeTooLong
	}
}

// checkImportance adds `invalid_format` for a stored Importance value that is
// not one of the schema `Importance`; the request validator answers it first,
// this check keeps the database CHECK from ever answering a 500.
func checkImportance(field string, value sql.NullString, fields map[string]apigen.FieldCode) {
	if value.Valid && !apigen.Importance(value.String).Valid() {
		fields[field] = apigen.FieldCodeInvalidFormat
	}
}

// checkIDList adds the field error of a list of Tag ids: the Tag itself (self,
// 0 = none) is `invalid_format`, an id given twice is `duplicate`.
func checkIDList(field string, ids []int64, self int64, fields map[string]apigen.FieldCode) {
	seen := make(map[int64]bool, len(ids))

	for _, id := range ids {
		if self != 0 && id == self {
			fields[field] = apigen.FieldCodeInvalidFormat

			return
		}

		if seen[id] {
			fields[field] = apigen.FieldCodeDuplicate
		}

		seen[id] = true
	}
}

// requireTags answers the 404 of A-7 when one of ids names no Tag. ids holds
// no repeats (checkIDList runs first).
func requireTags(ctx context.Context, q *store.Queries, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}

	found, err := q.ListTagIDs(ctx, ids)
	if err != nil {
		return err
	}

	if len(found) != len(ids) {
		return NotFound()
	}

	return nil
}

// checkTagNameFree answers the 409 `name_taken` of P-23 when another Tag than
// self already holds nameKey.
func checkTagNameFree(ctx context.Context, q *store.Queries, nameKey string, self int64) error {
	id, err := q.GetTagIDByNameKey(ctx, nameKey)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return err
	case id != self:
		return Conflict(apigen.ErrorCodeNameTaken)
	}

	return nil
}

// writeIncompatibilities inserts the incompatible list of one Tag; the
// direction is date Tag → Task Tags (P-23).
func writeIncompatibilities(ctx context.Context, q *store.Queries, tagID int64, ids []int64) error {
	for _, id := range ids {
		if err := q.InsertTagIncompatibility(ctx, store.InsertTagIncompatibilityParams{
			TagID:             tagID,
			IncompatibleTagID: id,
		}); err != nil {
			return err
		}
	}

	return nil
}

// sameIDSet reports whether two id lists without repeats hold the same ids.
func sameIDSet(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}

	set := make(map[int64]bool, len(a))

	for _, id := range a {
		set[id] = true
	}

	for _, id := range b {
		if !set[id] {
			return false
		}
	}

	return true
}

// tagsError maps err to the API error of a Tag operation: the *Error a handler
// already built, `sql.ErrNoRows` as the 404 of A-7, anything else as a logged
// 500 that carries no database details.
func (s *Server) tagsError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "tags failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
