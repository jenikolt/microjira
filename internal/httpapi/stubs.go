// Stubs: each feature task deletes the methods it implements.
package httpapi

import (
	"context"

	"microjira/internal/apigen"
)

// GetAgenda Get the Agenda
// (GET /agenda)
func (s *Server) GetAgenda(_ context.Context, _ apigen.GetAgendaRequestObject) (apigen.GetAgendaResponseObject, error) {
	return nil, ErrNotImplemented
}

// DownloadBackup Download a backup archive
// (GET /backup/archive)
func (s *Server) DownloadBackup(_ context.Context, _ apigen.DownloadBackupRequestObject) (apigen.DownloadBackupResponseObject, error) {
	return nil, ErrNotImplemented
}
