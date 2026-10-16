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

// DeleteAttachment Delete an Attachment
// (DELETE /attachments/{attachmentId})
func (s *Server) DeleteAttachment(_ context.Context, _ apigen.DeleteAttachmentRequestObject) (apigen.DeleteAttachmentResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetAttachmentFile Download the image of an Attachment
// (GET /attachments/{attachmentId})
func (s *Server) GetAttachmentFile(_ context.Context, _ apigen.GetAttachmentFileRequestObject) (apigen.GetAttachmentFileResponseObject, error) {
	return nil, ErrNotImplemented
}

// Login Log in with the Owner password
// (POST /auth/login)
func (s *Server) Login(_ context.Context, _ apigen.LoginRequestObject) (apigen.LoginResponseObject, error) {
	return nil, ErrNotImplemented
}

// Logout End the current session
// (POST /auth/logout)
func (s *Server) Logout(_ context.Context, _ apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error) {
	return nil, ErrNotImplemented
}

// LogoutAll End all sessions
// (POST /auth/logout-all)
func (s *Server) LogoutAll(_ context.Context, _ apigen.LogoutAllRequestObject) (apigen.LogoutAllResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetSession Check the current session
// (GET /auth/session)
func (s *Server) GetSession(_ context.Context, _ apigen.GetSessionRequestObject) (apigen.GetSessionResponseObject, error) {
	return nil, ErrNotImplemented
}

// DownloadBackup Download a backup archive
// (GET /backup/archive)
func (s *Server) DownloadBackup(_ context.Context, _ apigen.DownloadBackupRequestObject) (apigen.DownloadBackupResponseObject, error) {
	return nil, ErrNotImplemented
}

// DeleteColumn Delete a Column
// (DELETE /columns/{columnId})
func (s *Server) DeleteColumn(_ context.Context, _ apigen.DeleteColumnRequestObject) (apigen.DeleteColumnResponseObject, error) {
	return nil, ErrNotImplemented
}

// UpdateColumn Rename a Column or change its Final flag
// (PATCH /columns/{columnId})
func (s *Server) UpdateColumn(_ context.Context, _ apigen.UpdateColumnRequestObject) (apigen.UpdateColumnResponseObject, error) {
	return nil, ErrNotImplemented
}

// ArchiveColumn Archive all Tasks of a Final column
// (POST /columns/{columnId}/archive-all)
func (s *Server) ArchiveColumn(_ context.Context, _ apigen.ArchiveColumnRequestObject) (apigen.ArchiveColumnResponseObject, error) {
	return nil, ErrNotImplemented
}

// MoveColumn Move a Column on its Board
// (POST /columns/{columnId}/move)
func (s *Server) MoveColumn(_ context.Context, _ apigen.MoveColumnRequestObject) (apigen.MoveColumnResponseObject, error) {
	return nil, ErrNotImplemented
}

// ListProjects List all Projects
// (GET /projects)
func (s *Server) ListProjects(_ context.Context, _ apigen.ListProjectsRequestObject) (apigen.ListProjectsResponseObject, error) {
	return nil, ErrNotImplemented
}

// CreateProject Create a Project
// (POST /projects)
func (s *Server) CreateProject(_ context.Context, _ apigen.CreateProjectRequestObject) (apigen.CreateProjectResponseObject, error) {
	return nil, ErrNotImplemented
}

// DeleteProject Delete a Project
// (DELETE /projects/{projectId})
func (s *Server) DeleteProject(_ context.Context, _ apigen.DeleteProjectRequestObject) (apigen.DeleteProjectResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetProject Get a Project
// (GET /projects/{projectId})
func (s *Server) GetProject(_ context.Context, _ apigen.GetProjectRequestObject) (apigen.GetProjectResponseObject, error) {
	return nil, ErrNotImplemented
}

// UpdateProject Change a Project
// (PATCH /projects/{projectId})
func (s *Server) UpdateProject(_ context.Context, _ apigen.UpdateProjectRequestObject) (apigen.UpdateProjectResponseObject, error) {
	return nil, ErrNotImplemented
}

// ListArchive List the Archived Tasks of a Project
// (GET /projects/{projectId}/archive)
func (s *Server) ListArchive(_ context.Context, _ apigen.ListArchiveRequestObject) (apigen.ListArchiveResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetBoard Get the Board of a Project
// (GET /projects/{projectId}/board)
func (s *Server) GetBoard(_ context.Context, _ apigen.GetBoardRequestObject) (apigen.GetBoardResponseObject, error) {
	return nil, ErrNotImplemented
}

// CreateColumn Add a Column to a Project
// (POST /projects/{projectId}/columns)
func (s *Server) CreateColumn(_ context.Context, _ apigen.CreateColumnRequestObject) (apigen.CreateColumnResponseObject, error) {
	return nil, ErrNotImplemented
}

// MoveProject Move a Project in the sidebar order
// (POST /projects/{projectId}/move)
func (s *Server) MoveProject(_ context.Context, _ apigen.MoveProjectRequestObject) (apigen.MoveProjectResponseObject, error) {
	return nil, ErrNotImplemented
}

// SearchTasks Search the Board of a Project
// (GET /projects/{projectId}/search)
func (s *Server) SearchTasks(_ context.Context, _ apigen.SearchTasksRequestObject) (apigen.SearchTasksResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetSettings Get the Instance settings
// (GET /settings)
func (s *Server) GetSettings(_ context.Context, _ apigen.GetSettingsRequestObject) (apigen.GetSettingsResponseObject, error) {
	return nil, ErrNotImplemented
}

// UpdateSettings Change the Instance settings
// (PATCH /settings)
func (s *Server) UpdateSettings(_ context.Context, _ apigen.UpdateSettingsRequestObject) (apigen.UpdateSettingsResponseObject, error) {
	return nil, ErrNotImplemented
}

// CreateTask Create a Task
// (POST /tasks)
func (s *Server) CreateTask(_ context.Context, _ apigen.CreateTaskRequestObject) (apigen.CreateTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// DeleteTask Delete a Task
// (DELETE /tasks/{taskId})
func (s *Server) DeleteTask(_ context.Context, _ apigen.DeleteTaskRequestObject) (apigen.DeleteTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetTask Get a Task
// (GET /tasks/{taskId})
func (s *Server) GetTask(_ context.Context, _ apigen.GetTaskRequestObject) (apigen.GetTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// UpdateTask Change Task fields
// (PATCH /tasks/{taskId})
func (s *Server) UpdateTask(_ context.Context, _ apigen.UpdateTaskRequestObject) (apigen.UpdateTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// ArchiveTask Archive a Task
// (POST /tasks/{taskId}/archive)
func (s *Server) ArchiveTask(_ context.Context, _ apigen.ArchiveTaskRequestObject) (apigen.ArchiveTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// ListAttachments List the Attachments of a Task
// (GET /tasks/{taskId}/attachments)
func (s *Server) ListAttachments(_ context.Context, _ apigen.ListAttachmentsRequestObject) (apigen.ListAttachmentsResponseObject, error) {
	return nil, ErrNotImplemented
}

// UploadAttachment Upload an image Attachment
// (POST /tasks/{taskId}/attachments)
func (s *Server) UploadAttachment(_ context.Context, _ apigen.UploadAttachmentRequestObject) (apigen.UploadAttachmentResponseObject, error) {
	return nil, ErrNotImplemented
}

// CompleteTask Complete a Task
// (POST /tasks/{taskId}/complete)
func (s *Server) CompleteTask(_ context.Context, _ apigen.CompleteTaskRequestObject) (apigen.CompleteTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// MoveTask Move a Task within its Board
// (POST /tasks/{taskId}/move)
func (s *Server) MoveTask(_ context.Context, _ apigen.MoveTaskRequestObject) (apigen.MoveTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// MoveTaskToProject Move a Task to another Project
// (POST /tasks/{taskId}/move-to-project)
func (s *Server) MoveTaskToProject(_ context.Context, _ apigen.MoveTaskToProjectRequestObject) (apigen.MoveTaskToProjectResponseObject, error) {
	return nil, ErrNotImplemented
}

// RestoreTask Restore an Archived Task
// (POST /tasks/{taskId}/restore)
func (s *Server) RestoreTask(_ context.Context, _ apigen.RestoreTaskRequestObject) (apigen.RestoreTaskResponseObject, error) {
	return nil, ErrNotImplemented
}

// ListTimeEntries List the Time entries of a Task
// (GET /tasks/{taskId}/time-entries)
func (s *Server) ListTimeEntries(_ context.Context, _ apigen.ListTimeEntriesRequestObject) (apigen.ListTimeEntriesResponseObject, error) {
	return nil, ErrNotImplemented
}

// CreateTimeEntry Add a Time entry to a Task
// (POST /tasks/{taskId}/time-entries)
func (s *Server) CreateTimeEntry(_ context.Context, _ apigen.CreateTimeEntryRequestObject) (apigen.CreateTimeEntryResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetTelegramStatus Get the Bot status
// (GET /telegram)
func (s *Server) GetTelegramStatus(_ context.Context, _ apigen.GetTelegramStatusRequestObject) (apigen.GetTelegramStatusResponseObject, error) {
	return nil, ErrNotImplemented
}

// UnlinkTelegram Unlink the Linked chat
// (DELETE /telegram/link)
func (s *Server) UnlinkTelegram(_ context.Context, _ apigen.UnlinkTelegramRequestObject) (apigen.UnlinkTelegramResponseObject, error) {
	return nil, ErrNotImplemented
}

// StartTelegramLink Start linking a Telegram chat
// (POST /telegram/link)
func (s *Server) StartTelegramLink(_ context.Context, _ apigen.StartTelegramLinkRequestObject) (apigen.StartTelegramLinkResponseObject, error) {
	return nil, ErrNotImplemented
}

// SendTelegramTest Send a test message
// (POST /telegram/test)
func (s *Server) SendTelegramTest(_ context.Context, _ apigen.SendTelegramTestRequestObject) (apigen.SendTelegramTestResponseObject, error) {
	return nil, ErrNotImplemented
}

// DeleteTimeEntry Delete a Time entry
// (DELETE /time-entries/{entryId})
func (s *Server) DeleteTimeEntry(_ context.Context, _ apigen.DeleteTimeEntryRequestObject) (apigen.DeleteTimeEntryResponseObject, error) {
	return nil, ErrNotImplemented
}

// UpdateTimeEntry Change a Time entry
// (PATCH /time-entries/{entryId})
func (s *Server) UpdateTimeEntry(_ context.Context, _ apigen.UpdateTimeEntryRequestObject) (apigen.UpdateTimeEntryResponseObject, error) {
	return nil, ErrNotImplemented
}

// GetTimesheet Get the Timesheet of one week
// (GET /timesheet)
func (s *Server) GetTimesheet(_ context.Context, _ apigen.GetTimesheetRequestObject) (apigen.GetTimesheetResponseObject, error) {
	return nil, ErrNotImplemented
}
