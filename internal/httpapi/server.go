package httpapi

import (
	"context"
	"database/sql"

	"microjira/internal/apigen"
	"microjira/internal/attachments"
	"microjira/internal/auth"
	"microjira/internal/clock"
	"microjira/internal/db/store"
	"microjira/internal/security"
)

// Deps are the dependencies every handler of internal/httpapi shares: the
// Instance database, the one time source and the version string (A-9), plus the
// services internal/app started before the server (007).
type Deps struct {
	DB      *sql.DB
	Clock   clock.Clock
	Version string
	// Auth owns the password check, the sessions and the login throttle (A-8).
	Auth *auth.Service
	// CSRF is the cross-origin guard of A-8; 009 refreshes its trusted origin
	// after updateSettings.
	CSRF *security.CSRF
	// Telegram is the Bot of the Instance (P-16.1); nil only in a Server built
	// without one.
	Telegram TelegramService
	// Attachments stores the image files under the data directory (A-12).
	Attachments *attachments.Store
}

// Server implements the generated strict server. It holds the sqlc queries, the
// one database handle (one transaction per multi-row change, A-6), the clock and
// the services; each feature task adds its file next to stubs.go.
type Server struct {
	q        *store.Queries
	db       *sql.DB
	clock    clock.Clock
	version  string
	auth     *auth.Service
	csrf     *security.CSRF
	telegram TelegramService
	// attachments is the data-directory storage of P-11 (A-12).
	attachments *attachments.Store
}

var _ apigen.StrictServerInterface = (*Server)(nil)

// New builds the Server over the Instance database.
func New(d Deps) *Server {
	return &Server{
		q:           store.New(d.DB),
		db:          d.DB,
		clock:       d.Clock,
		version:     d.Version,
		auth:        d.Auth,
		csrf:        d.CSRF,
		telegram:    d.Telegram,
		attachments: d.Attachments,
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
