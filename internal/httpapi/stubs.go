// Stubs: each feature task deletes the methods it implements.
package httpapi

import (
	"context"

	"microjira/internal/apigen"
)

// DownloadBackup Download a backup archive
// (GET /backup/archive)
func (s *Server) DownloadBackup(_ context.Context, _ apigen.DownloadBackupRequestObject) (apigen.DownloadBackupResponseObject, error) {
	return nil, ErrNotImplemented
}
