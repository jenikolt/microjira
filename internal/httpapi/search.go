// search.go implements searchTasks (P-12, P-13, A-13): the ids of the
// non-Archived Tasks of one Project whose Title or Description holds the query.
// The client hides every other Card.
package httpapi

import (
	"context"

	"microjira/internal/apigen"
	"microjira/internal/db/store"
	"microjira/internal/markdown"
)

// SearchTasks answers GET /api/v1/projects/{projectId}/search?q= (P-12): the
// ids of the Tasks of the Project whose `search_text` holds the query, ignoring
// case and with «ё» equal to «е». The query is not trimmed here — the client
// sends it trimmed and never empty — and its LIKE metacharacters are escaped,
// so `%` and `_` match themselves (A-13). An unknown Project is the 404 of A-7
// (`GetProject` first), a Project without a match answers `{"taskIds":[]}`.
func (s *Server) SearchTasks(ctx context.Context, request apigen.SearchTasksRequestObject) (apigen.SearchTasksResponseObject, error) {
	// The Project is read first: the contract answers 404 for an unknown one
	// before it looks at any Task (010 provides the query).
	if _, err := s.q.GetProject(ctx, request.ProjectId); err != nil {
		return nil, s.projectsError(ctx, err)
	}

	rows, err := s.q.SearchTaskIDs(ctx, store.SearchTaskIDsParams{
		ProjectID: request.ProjectId,
		Pattern:   markdown.EscapeLike(markdown.NormalizeQuery(request.Params.Q)),
	})
	if err != nil {
		return nil, s.projectsError(ctx, err)
	}

	// make, never nil: no match must answer `{"taskIds":[]}` (A-7).
	ids := make([]int64, 0, len(rows))
	ids = append(ids, rows...)

	return apigen.SearchTasks200JSONResponse{TaskIds: ids}, nil
}
