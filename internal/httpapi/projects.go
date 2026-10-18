// projects.go implements the Project operations of P-2 on the projects and
// columns tables: the list, the create with the three default Columns, the read,
// the merge and the delete.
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

// The P-2 limits of a Project; they are counted in Unicode code points after
// trimming (data-model.md Conventions).
const (
	projectNameMaxLength        = 60
	projectDescriptionMaxLength = 2000
)

// defaultColumns are the three Columns P-2 gives every new Project, left to
// right; the last one is a Final column. Their names are data, not UI copy, so
// they live here and not in web/src/i18n/ru.ts (A-14.9).
var defaultColumns = []struct {
	name  string
	final bool
}{
	{"Сделать", false},
	{"В работе", false},
	{"Готово", true},
}

// ListProjects answers GET /api/v1/projects (P-2) with every Project in manual
// order; an Instance without a Project answers `[]`, never `null` (A-7).
func (s *Server) ListProjects(ctx context.Context, _ apigen.ListProjectsRequestObject) (apigen.ListProjectsResponseObject, error) {
	rows, err := s.q.ListProjects(ctx)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	counts, err := overdueCounts(ctx, s.q, s.clock.Now().UnixMilli())
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.ListProjects200JSONResponse(toAPIProjects(rows, counts)), nil
}

// CreateProject answers POST /api/v1/projects (P-2): the name must be unique
// among Projects ignoring case, the color defaults to `blue`, and the Project
// goes to the end of the order with the three default Columns. The name check,
// the row and its Columns are one transaction (A-6).
func (s *Server) CreateProject(ctx context.Context, request apigen.CreateProjectRequestObject) (apigen.CreateProjectResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(nil)
	}

	body := *request.Body

	name := strings.TrimSpace(body.Name)
	description := ""

	if body.Description != nil {
		description = strings.TrimSpace(*body.Description)
	}

	color := apigen.ProjectColorBlue
	if body.Color != nil {
		color = *body.Color
	}

	fields := make(map[string]apigen.FieldCode)

	checkProjectFields(&name, &description, fields)

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	created, err := s.insertProject(ctx, insertProjectInput{
		name:        name,
		nameKey:     projectNameKey(name),
		description: description,
		color:       string(color),
		now:         s.clock.Now().UnixMilli(),
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.CreateProject201JSONResponse(toAPIProject(created, 0)), nil
}

// insertProjectInput is the field set insertProject writes.
type insertProjectInput struct {
	name        string
	nameKey     string
	description string
	color       string
	now         int64
}

// insertProject appends a Project and its three default Columns in one
// transaction (P-2, A-6) and answers the new row. A name_key another Project
// already holds is the 409 `name_taken` of A-7.
func (s *Server) insertProject(ctx context.Context, in insertProjectInput) (store.Project, error) {
	var created store.Project

	err := s.inTx(ctx, func(q *store.Queries) error {
		_, err := q.GetProjectIDByNameKey(ctx, in.nameKey)
		switch {
		case err == nil:
			return Conflict(apigen.ErrorCodeNameTaken)
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}

		count, err := q.CountProjects(ctx)
		if err != nil {
			return err
		}

		created, err = q.InsertProject(ctx, store.InsertProjectParams{
			Name:        in.name,
			NameKey:     in.nameKey,
			Description: in.description,
			Color:       in.color,
			Position:    count,
			CreatedAt:   in.now,
			UpdatedAt:   in.now,
		})
		if err != nil {
			return err
		}

		for index, column := range defaultColumns {
			if _, err := q.InsertColumn(ctx, store.InsertColumnParams{
				ProjectID: created.ID,
				Name:      column.name,
				NameKey:   projectNameKey(column.name),
				IsFinal:   boolColumn(column.final),
				Position:  int64(index),
				CreatedAt: in.now,
				UpdatedAt: in.now,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return store.Project{}, err
	}

	return created, nil
}

// GetProject answers GET /api/v1/projects/{projectId} (P-2); an unknown id is
// the 404 of A-7.
func (s *Server) GetProject(ctx context.Context, request apigen.GetProjectRequestObject) (apigen.GetProjectResponseObject, error) {
	row, err := s.q.GetProject(ctx, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	count, err := s.overdueCount(ctx, row.ID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.GetProject200JSONResponse(toAPIProject(row, count)), nil
}

// UpdateProject answers PATCH /api/v1/projects/{projectId} (P-2): a merge of the
// fields the body carries (A-7). An empty description clears the column, a body
// without a field changes nothing and writes nothing, and a name another Project
// holds is a 409 `name_taken`; changing only the case of its own name is allowed.
func (s *Server) UpdateProject(ctx context.Context, request apigen.UpdateProjectRequestObject) (apigen.UpdateProjectResponseObject, error) {
	row, err := s.q.GetProject(ctx, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	var patch apigen.ProjectPatch

	if request.Body != nil {
		patch = *request.Body
	}

	var trimmedName, trimmedDescription *string

	if patch.Name != nil {
		trimmed := strings.TrimSpace(*patch.Name)
		trimmedName = &trimmed
	}

	if patch.Description != nil {
		trimmed := strings.TrimSpace(*patch.Description)
		trimmedDescription = &trimmed
	}

	fields := make(map[string]apigen.FieldCode)

	checkProjectFields(trimmedName, trimmedDescription, fields)

	if len(fields) > 0 {
		return nil, Validation(fields)
	}

	if trimmedName == nil && trimmedDescription == nil && patch.Color == nil {
		count, err := s.overdueCount(ctx, row.ID)
		if err != nil {
			return nil, s.projectsError(ctx, err)
		}

		return apigen.UpdateProject200JSONResponse(toAPIProject(row, count)), nil
	}

	name := row.Name
	if trimmedName != nil {
		name = *trimmedName
	}

	description := row.Description
	if trimmedDescription != nil {
		description = *trimmedDescription
	}

	color := row.Color
	if patch.Color != nil {
		color = string(*patch.Color)
	}

	updated, err := s.updateProject(ctx, row.ID, projectUpdate{
		name:        name,
		nameKey:     projectNameKey(name),
		description: description,
		color:       color,
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	count, err := s.overdueCount(ctx, updated.ID)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.UpdateProject200JSONResponse(toAPIProject(updated, count)), nil
}

// projectUpdate is the field set the merge writes.
type projectUpdate struct {
	name        string
	nameKey     string
	description string
	color       string
}

// updateProject writes the merged row in one transaction (A-6): the name_key of
// another Project is the 409 `name_taken`, and `updated_at` is the clock of the
// Instance, not the request.
func (s *Server) updateProject(ctx context.Context, id int64, in projectUpdate) (store.Project, error) {
	var updated store.Project

	err := s.inTx(ctx, func(q *store.Queries) error {
		holder, err := q.GetProjectIDByNameKey(ctx, in.nameKey)
		switch {
		case err == nil && holder != id:
			return Conflict(apigen.ErrorCodeNameTaken)
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		}

		updated, err = q.UpdateProject(ctx, store.UpdateProjectParams{
			Name:        in.name,
			NameKey:     in.nameKey,
			Description: in.description,
			Color:       in.color,
			UpdatedAt:   s.clock.Now().UnixMilli(),
			ID:          id,
		})

		return err
	})
	if err != nil {
		return store.Project{}, err
	}

	return updated, nil
}

// DeleteProject answers DELETE /api/v1/projects/{projectId} (P-2) with 204: the
// row and its Columns (Tasks cascade from 011 on) go, and the remaining Projects
// keep their order with dense positions (P-5). 017 reads the Task ids inside the
// transaction and removes their Attachment files after the commit (A-12).
func (s *Server) DeleteProject(ctx context.Context, request apigen.DeleteProjectRequestObject) (apigen.DeleteProjectResponseObject, error) {
	id := request.ProjectId

	var taskIDs []int64

	err := s.inTx(ctx, func(q *store.Queries) error {
		if _, err := q.GetProject(ctx, id); err != nil {
			return err
		}

		ids, err := q.ListTaskIDsByProject(ctx, id)
		if err != nil {
			return err
		}

		taskIDs = ids

		if err := q.DeleteProject(ctx, id); err != nil {
			return err
		}

		return rewriteProjectPositions(ctx, q)
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	for _, taskID := range taskIDs {
		s.attachments.RemoveTaskDir(taskID)
	}

	return apigen.DeleteProject204Response{}, nil
}

// MoveProject answers POST /api/v1/projects/{projectId}/move (P-2, P-5). The
// checks run in the order of the contract: the Project must exist (404), `after`
// needs an `afterProjectId` (400 `errors.afterProjectId = required`) and that
// anchor must be another existing Project (409 `anchor_not_found`). Then every
// Position is rewritten to 0..n-1 in one transaction; a move never touches
// `updated_at`.
func (s *Server) MoveProject(ctx context.Context, request apigen.MoveProjectRequestObject) (apigen.MoveProjectResponseObject, error) {
	if request.Body == nil {
		return nil, Validation(map[string]apigen.FieldCode{"placement": apigen.FieldCodeRequired})
	}

	rows, err := s.q.ListProjects(ctx)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// The target scope is every other Project in its current order (A-7: the
	// anchor of a move is never the moved item itself).
	ids := make([]int64, 0, len(rows))
	moved := false

	for _, row := range rows {
		if row.ID == request.ProjectId {
			moved = true

			continue
		}

		ids = append(ids, row.ID)
	}

	if !moved {
		return nil, NotFound()
	}

	order, err := placeID(ids, request.ProjectId, request.Body.Placement, request.Body.AfterProjectId)
	if err != nil {
		if errors.Is(err, errAnchorRequired) {
			return nil, Validation(map[string]apigen.FieldCode{"afterProjectId": apigen.FieldCodeRequired})
		}

		return nil, Conflict(apigen.ErrorCodeAnchorNotFound)
	}

	err = s.inTx(ctx, func(q *store.Queries) error {
		for index, id := range order {
			if err := q.SetProjectPosition(ctx, store.SetProjectPositionParams{
				Position: int64(index),
				ID:       id,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	rows, err = s.q.ListProjects(ctx)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	counts, err := overdueCounts(ctx, s.q, s.clock.Now().UnixMilli())
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	return apigen.MoveProject200JSONResponse(toAPIProjects(rows, counts)), nil
}

// rewriteProjectPositions writes 0..n-1 into the Position of every Project in
// its current order (P-5, data-model.md Conventions). It runs inside a
// transaction and keeps the order of the rows it reads.
func rewriteProjectPositions(ctx context.Context, q *store.Queries) error {
	rows, err := q.ListProjects(ctx)
	if err != nil {
		return err
	}

	for index, row := range rows {
		if row.Position == int64(index) {
			continue
		}

		if err := q.SetProjectPosition(ctx, store.SetProjectPositionParams{
			Position: int64(index),
			ID:       row.ID,
		}); err != nil {
			return err
		}
	}

	return nil
}

// checkProjectFields adds the field errors of the fields a request carries
// (A-7, D5): nil means "not in the request". The lengths are counted in Unicode
// code points after trimming.
func checkProjectFields(name *string, description *string, fields map[string]apigen.FieldCode) {
	if name != nil {
		switch count := utf8.RuneCountInString(*name); {
		case count == 0:
			fields["name"] = apigen.FieldCodeRequired
		case count > projectNameMaxLength:
			fields["name"] = apigen.FieldCodeTooLong
		}
	}

	if description != nil && utf8.RuneCountInString(*description) > projectDescriptionMaxLength {
		fields["description"] = apigen.FieldCodeTooLong
	}
}

// projectNameKey is the one normalized form of a name (data-model.md
// Conventions): strings.ToLower folds Cyrillic and SQLite lower() does not, so
// the key is computed here and nowhere else.
func projectNameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// overdueCounts answers the Overdue count of every Project (P-6, P-7): a Task
// with a Deadline moment not later than now that is neither Completed nor
// Archived. A Project without such a Task is missing from the map, and a caller
// reads 0 for it.
func overdueCounts(ctx context.Context, q *store.Queries, now int64) (map[int64]int32, error) {
	rows, err := q.ListOverdueCounts(ctx, sql.NullInt64{Int64: now, Valid: true})
	if err != nil {
		return nil, err
	}

	counts := make(map[int64]int32, len(rows))

	for _, row := range rows {
		counts[row.ProjectID] = int32(row.OverdueCount)
	}

	return counts, nil
}

// overdueCount answers the Overdue count of one Project.
func (s *Server) overdueCount(ctx context.Context, projectID int64) (int32, error) {
	counts, err := overdueCounts(ctx, s.q, s.clock.Now().UnixMilli())
	if err != nil {
		return 0, err
	}

	return counts[projectID], nil
}

// toAPIProject maps the projects row to the API schema (A-7). The Overdue count
// of the sidebar badge is the one overdueCounts reads for this Project.
func toAPIProject(row store.Project, overdueCount int32) apigen.Project {
	return apigen.Project{
		Id:           row.ID,
		Name:         row.Name,
		Description:  row.Description,
		Color:        apigen.ProjectColor(row.Color),
		Position:     int32(row.Position),
		OverdueCount: overdueCount,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

// toAPIProjects maps a list; the answer is make'd, never nil, so an Instance
// without a Project answers `[]` (A-7).
func toAPIProjects(rows []store.Project, counts map[int64]int32) []apigen.Project {
	projects := make([]apigen.Project, 0, len(rows))

	for _, row := range rows {
		projects = append(projects, toAPIProject(row, counts[row.ID]))
	}

	return projects
}

// projectsError maps err to the API error of a Project operation: the *Error a
// handler already built, `sql.ErrNoRows` as the 404 of A-7, anything else as a
// logged 500 that carries no database details.
func (s *Server) projectsError(ctx context.Context, err error) *Error {
	var apiErr *Error

	if errors.As(err, &apiErr) {
		return apiErr
	}

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound()
	}

	slog.ErrorContext(ctx, "projects failed", "err", err)

	return NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
