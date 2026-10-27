// board.go implements getBoard (P-3, P-5, P-6, P-12, P-13): the Project, its
// Columns with their Task counts and the Cards of its non-Archived Tasks.
package httpapi

import (
	"context"
	"database/sql"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/planning"
)

// GetBoard answers GET /api/v1/projects/{projectId}/board (P-3): the Project,
// its Columns by Position left to right and the Cards of its non-Archived Tasks,
// by Column Position and then by Task Position; an unknown Project is the 404 of
// A-7. Archived Tasks are never on the Board (P-13). A read needs no
// transaction (A-6).
func (s *Server) GetBoard(ctx context.Context, request apigen.GetBoardRequestObject) (apigen.GetBoardResponseObject, error) {
	row, err := s.q.GetProject(ctx, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	columns, err := columnsWithCounts(ctx, s.q, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	rows, err := s.q.ListBoardCards(ctx, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	counts, err := overdueCounts(ctx, s.q, s.clock.Now().UnixMilli())
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	attachmentCounts, err := projectAttachmentCounts(ctx, s.q, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// Spent time and the Time entry count of every Card come from one query for
	// the whole Board, not from one per Card (P-9).
	totals, err := projectTimeTotals(ctx, s.q, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// The Tags of every Card come from one query for the whole Board, not from
	// one per Card (P-23).
	taskTags, tags, err := projectTaskTags(ctx, s.q, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// The Recurrence flag of every Card comes from one set for the whole Board,
	// not from one query per Card (P-27).
	recurring, err := projectRecurrenceSet(ctx, s.q, request.ProjectId)
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// make, never nil: a Project without a Task answers `cards: []` (A-7).
	cards := make([]apigen.Card, 0, len(rows))

	for _, card := range rows {
		cards = append(cards, toAPICard(card, attachmentCounts[card.ID], totals[card.ID], taskTags[card.ID], tags, recurring[card.ID]))
	}

	return apigen.GetBoard200JSONResponse{
		Project: toAPIProject(row, counts[row.ID]),
		Columns: columns,
		Cards:   cards,
	}, nil
}

// toAPICard maps one row of ListBoardCards to the Card schema (A-7). The row
// carries everything but the derived values: attachmentCount is the number of
// rows of 017, spentMinutes and timeEntryCount come from the timeTotals of 018,
// tagIDs are the Card's Tag ids in name order and tags the defaults of the
// Board's Tags (P-23); hasRecurrence says the Task has a Recurrence (P-27).
func toAPICard(
	row store.ListBoardCardsRow,
	attachmentCount int32,
	totals timeTotals,
	tagIDs []int64,
	tags planning.Tags,
	hasRecurrence bool,
) apigen.Card {
	// make, never nil: a Card without a Tag answers `tagIds: []` (A-7).
	ids := make([]int64, 0, len(tagIDs))
	ids = append(ids, tagIDs...)

	return apigen.Card{
		TagIds:              ids,
		EffectiveImportance: effectiveImportance(row.Importance, ids, tags),
		Id:                  row.ID,
		ProjectId:           row.ProjectID,
		ColumnId:            row.ColumnID,
		Position:            int32(row.Position),
		Title:               row.Title,
		DeadlineDate:        nullableString(row.DeadlineDate),
		DeadlineTime:        nullableString(row.DeadlineTime),
		DeadlineAt:          nullableInt64(row.DeadlineAt),
		EstimateMinutes:     nullableInt32(row.EstimateMinutes),
		SpentMinutes:        totals.spent,
		ChecklistTotal:      int32(row.ChecklistTotal),
		ChecklistDone:       int32(row.ChecklistDone),
		AttachmentCount:     attachmentCount,
		TimeEntryCount:      totals.count,
		Muted:               row.Muted != 0,
		CompletedAt:         nullableInt64(row.CompletedAt),
		Version:             row.Version,
		PlanDate:            nullableString(row.PlanDate),
		HasRecurrence:       hasRecurrence,
	}
}

// projectAttachmentCounts answers the Attachment count of every Task of one
// Project that has at least one (P-11); a Task without one is missing from the
// map and a caller reads 0 for it.
func projectAttachmentCounts(ctx context.Context, q *store.Queries, projectID int64) (map[int64]int32, error) {
	rows, err := q.ListProjectAttachmentCounts(ctx, projectID)
	if err != nil {
		return nil, err
	}

	counts := make(map[int64]int32, len(rows))

	for _, row := range rows {
		counts[row.TaskID] = int32(row.AttachmentCount)
	}

	return counts, nil
}

// projectTaskTags answers the Tag ids of every non-Archived Task of one Project
// that has a Tag, in name order, and the defaults of those Tags (P-23); a Task
// without a Tag is missing from the map.
func projectTaskTags(ctx context.Context, q *store.Queries, projectID int64) (map[int64][]int64, planning.Tags, error) {
	rows, err := q.ListProjectTaskTags(ctx, projectID)
	if err != nil {
		return nil, nil, err
	}

	taskTags := make(map[int64][]int64)
	tags := make(planning.Tags)

	for _, row := range rows {
		taskTags[row.TaskID] = append(taskTags[row.TaskID], row.TagID)
		tags[row.TagID] = planning.TagInfo{Default: planning.Importance(row.DefaultImportance.String)}
	}

	return taskTags, tags, nil
}

// nullableInt32 maps a nullable INTEGER column to the pointer the Card schema
// uses; `estimate_minutes` is bounded well inside int32 by the schema
// (data-model.md).
func nullableInt32(value sql.NullInt64) *int32 {
	if !value.Valid {
		return nil
	}

	stored := int32(value.Int64)

	return &stored
}
