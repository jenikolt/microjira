package httpapi

import (
	"context"
	"database/sql"

	"microjira/internal/apigen"
	"microjira/internal/clock"
	"microjira/internal/db/store"
)

// Deps are the dependencies every handler of internal/httpapi shares: the
// Instance database, the one time source and the version string (A-9).
type Deps struct {
	DB      *sql.DB
	Clock   clock.Clock
	Version string
}

// Server implements the generated strict server. It holds the sqlc queries and
// the clock; each feature task adds its file next to stubs.go.
type Server struct {
	q       *store.Queries
	clock   clock.Clock
	version string
}

var _ apigen.StrictServerInterface = (*Server)(nil)

// New builds the Server over the Instance database.
func New(d Deps) *Server {
	return &Server{
		q:       store.New(d.DB),
		clock:   d.Clock,
		version: d.Version,
	}
}

// GetMeta answers GET /api/v1/meta with the version of GET /healthz and the
// server time in Unix milliseconds (P-18, P-19).
func (s *Server) GetMeta(_ context.Context, _ apigen.GetMetaRequestObject) (apigen.GetMetaResponseObject, error) {
	return apigen.GetMeta200JSONResponse{
		Version:    s.version,
		ServerTime: s.clock.Now().UnixMilli(),
	}, nil
}
