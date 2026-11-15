// read_tools.go is the nine read tools of mcp.md section 5. Each one calls the
// REST operations of that table in order and answers with their response bodies
// unchanged.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

const (
	projectsPath      = "/api/v1/projects"
	tasksPath         = "/api/v1/tasks/"
	attachmentsPath   = "/api/v1/attachments/"
	boardSuffix       = "/board"
	searchSuffix      = "/search"
	attachmentsSuffix = "/attachments"
	// timeEntriesSuffix is the Time entry list of one Task (P-9).
	timeEntriesSuffix = "/time-entries"
)

// registerReadTools adds the read tools in the order of mcp.md section 5.
func (e *endpoint) registerReadTools(server *sdk.Server) {
	e.addTool(server, &sdk.Tool{
		Name: "list_projects",
		Description: "List every Project with its Board Columns, in sidebar order. " +
			"Uses listProjects and getBoard. A Project has one Board; its Columns run left to right.",
		Annotations: readAnnotations(),
	}, e.listProjects)

	e.addTool(server, &sdk.Tool{
		Name: "get_board",
		Description: "Get the Board of one Project: its Columns left to right and the Cards of its " +
			"non-Archived Tasks in Board order. Uses getBoard.",
		Annotations: readAnnotations(),
	}, e.getBoard)

	e.addTool(server, &sdk.Tool{
		Name: "search_tasks",
		Description: "Search the non-Archived Tasks of one Project or of every Project by Title and " +
			"Description, ignoring case. Uses searchTasks, then getBoard; matches come in Project order, then Board order.",
		Annotations: readAnnotations(),
	}, e.searchTasks)

	e.addTool(server, &sdk.Tool{
		Name: "get_agenda",
		Description: "Get the Agenda: the Tasks with a Deadline that are neither Completed nor " +
			"Archived, in the groups overdue, today and upcoming. Uses getAgenda.",
		Annotations: readAnnotations(),
	}, e.getAgenda)

	e.addTool(server, &sdk.Tool{
		Name:        "list_tags",
		Description: "List every Tag in name order, with its default Importance and its incompatible Tags. Uses listTags.",
		Annotations: readAnnotations(),
	}, e.listTags)

	e.addTool(server, &sdk.Tool{
		Name: "get_day_plan",
		Description: "Get the Day plan of one date: the Tags of its Day rules, the Day capacity and " +
			"the Tasks whose planDate is that date. Uses getDayPlan.",
		Annotations: readAnnotations(),
	}, e.getDayPlan)

	e.addTool(server, &sdk.Tool{
		Name: "get_task",
		Description: "Get one Task with its Attachments and Time entries. Uses getTask, " +
			"listAttachments and listTimeEntries. Read it before update_task: it carries the version.",
		Annotations: readAnnotations(),
	}, e.getTask)

	e.addTool(server, &sdk.Tool{
		Name: "get_attachment",
		Description: "Get the image file of one Attachment, plus its file name, type and size. Uses " +
			"getAttachmentFile; a client that supports images shows the picture.",
		Annotations: readAnnotations(),
	}, e.getAttachment)

	e.addTool(server, &sdk.Tool{
		Name: "get_timesheet",
		Description: "Get the Timesheet of one ISO week, Monday to Sunday, from every Project or " +
			"from one Project. Uses getTimesheet.",
		Annotations: readAnnotations(),
	}, e.getTimesheet)
}

// listProjectsInput has no fields: list_projects takes no argument.
type listProjectsInput struct{}

// getBoardInput names the Project of the Board.
type getBoardInput struct {
	ProjectID int64 `json:"projectId" jsonschema:"Project id."`
}

// searchTasksInput narrows a Board search.
type searchTasksInput struct {
	Query     string `json:"query" jsonschema:"Search text."`
	ProjectID *int64 `json:"projectId,omitempty" jsonschema:"Only this Project; absent = every Project in sidebar order."`
}

// getAgendaInput has no fields: get_agenda takes no argument.
type getAgendaInput struct{}

// listTagsInput has no fields: list_tags takes no argument.
type listTagsInput struct{}

// getDayPlanInput names the date, absent for today.
type getDayPlanInput struct {
	Date *string `json:"date,omitempty" jsonschema:"The local date YYYY-MM-DD; absent = today in the Owner time zone."`
}

// getTaskInput names the Task.
type getTaskInput struct {
	TaskID int64 `json:"taskId" jsonschema:"Task id."`
}

// getAttachmentInput names the Attachment.
type getAttachmentInput struct {
	AttachmentID int64 `json:"attachmentId" jsonschema:"Attachment id."`
}

// getTimesheetInput narrows the Timesheet.
type getTimesheetInput struct {
	Week      *string `json:"week,omitempty" jsonschema:"ISO week, for example 2026-W42; absent = the current week in the Owner time zone."`
	ProjectID *int64  `json:"projectId,omitempty" jsonschema:"Only Time entries of Tasks of this Project."`
}

// projectColumns is one list_projects item: the Project body and its Board
// Columns, both unchanged.
type projectColumns struct {
	Project json.RawMessage `json:"project"`
	Columns json.RawMessage `json:"columns"`
}

// searchMatch is one search_tasks match: the Card body and where it sits.
type searchMatch struct {
	ProjectID   int64           `json:"projectId"`
	ProjectName string          `json:"projectName"`
	ColumnID    int64           `json:"columnId"`
	ColumnName  string          `json:"columnName"`
	Card        json.RawMessage `json:"card"`
}

// listProjects answers the sidebar order and one Board per Project.
func (e *endpoint) listProjects(ctx context.Context, _ listProjectsInput) (outcome, *failure) {
	projects, fail := e.projects(ctx)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{"projects": projects}), nil
}

// projects calls listProjects and getBoard for each Project.
func (e *endpoint) projects(ctx context.Context) ([]projectColumns, *failure) {
	response, fail := e.api.get(ctx, projectsPath, nil)
	if fail != nil {
		return nil, fail
	}

	var rows []json.RawMessage
	if err := json.Unmarshal(response.body, &rows); err != nil {
		return nil, internalFailure()
	}

	projects := make([]projectColumns, 0, len(rows))

	for _, row := range rows {
		var project struct {
			Id int64 `json:"id"`
		}

		if err := json.Unmarshal(row, &project); err != nil {
			return nil, internalFailure()
		}

		board, fail := e.api.get(ctx, boardPath(project.Id), nil)
		if fail != nil {
			return nil, fail
		}

		var body struct {
			Columns json.RawMessage `json:"columns"`
		}

		if err := json.Unmarshal(board.body, &body); err != nil {
			return nil, internalFailure()
		}

		projects = append(projects, projectColumns{Project: row, Columns: body.Columns})
	}

	return projects, nil
}

// getBoard answers one Board body unchanged.
func (e *endpoint) getBoard(ctx context.Context, in getBoardInput) (outcome, *failure) {
	response, fail := e.api.get(ctx, boardPath(in.ProjectID), nil)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{"board": json.RawMessage(response.body)}), nil
}

// searchTasks calls searchTasks and getBoard per Project and walks the Board in
// its own order, so matches come in Project order, then Board order.
func (e *endpoint) searchTasks(ctx context.Context, in searchTasksInput) (outcome, *failure) {
	var ids []int64

	if in.ProjectID != nil {
		ids = []int64{*in.ProjectID}
	} else {
		response, fail := e.api.get(ctx, projectsPath, nil)
		if fail != nil {
			return outcome{}, fail
		}

		var rows []struct {
			Id int64 `json:"id"`
		}

		if err := json.Unmarshal(response.body, &rows); err != nil {
			return outcome{}, internalFailure()
		}

		for _, row := range rows {
			ids = append(ids, row.Id)
		}
	}

	var matches []searchMatch

	query := url.Values{"q": {in.Query}}

	for _, id := range ids {
		found, fail := e.api.get(ctx, searchPath(id), query)
		if fail != nil {
			return outcome{}, fail
		}

		var result struct {
			TaskIds []int64 `json:"taskIds"`
		}

		if err := json.Unmarshal(found.body, &result); err != nil {
			return outcome{}, internalFailure()
		}

		board, fail := e.api.get(ctx, boardPath(id), nil)
		if fail != nil {
			return outcome{}, fail
		}

		var body struct {
			Project struct {
				Id   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"project"`
			Columns []struct {
				Id   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"columns"`
			Cards []json.RawMessage `json:"cards"`
		}

		if err := json.Unmarshal(board.body, &body); err != nil {
			return outcome{}, internalFailure()
		}

		matching := make(map[int64]bool, len(result.TaskIds))
		for _, taskID := range result.TaskIds {
			matching[taskID] = true
		}

		columnNames := make(map[int64]string, len(body.Columns))
		for _, column := range body.Columns {
			columnNames[column.Id] = column.Name
		}

		for _, card := range body.Cards {
			var identity struct {
				Id       int64 `json:"id"`
				ColumnId int64 `json:"columnId"`
			}

			if err := json.Unmarshal(card, &identity); err != nil {
				return outcome{}, internalFailure()
			}

			if !matching[identity.Id] {
				continue
			}

			matches = append(matches, searchMatch{
				ProjectID:   body.Project.Id,
				ProjectName: body.Project.Name,
				ColumnID:    identity.ColumnId,
				ColumnName:  columnNames[identity.ColumnId],
				Card:        card,
			})
		}
	}

	return structuredOut(map[string]any{"matches": matches}), nil
}

// getAgenda answers the Agenda body unchanged.
func (e *endpoint) getAgenda(ctx context.Context, _ getAgendaInput) (outcome, *failure) {
	response, fail := e.api.get(ctx, "/api/v1/agenda", nil)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{"agenda": json.RawMessage(response.body)}), nil
}

// listTags answers the Tag list unchanged.
func (e *endpoint) listTags(ctx context.Context, _ listTagsInput) (outcome, *failure) {
	response, fail := e.api.get(ctx, "/api/v1/tags", nil)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{"tags": json.RawMessage(response.body)}), nil
}

// getDayPlan answers the Day plan body unchanged; an absent date is the API's
// today in the Owner time zone.
func (e *endpoint) getDayPlan(ctx context.Context, in getDayPlanInput) (outcome, *failure) {
	var query url.Values

	if in.Date != nil {
		query = url.Values{"date": {*in.Date}}
	}

	response, fail := e.api.get(ctx, "/api/v1/plan", query)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{"dayPlan": json.RawMessage(response.body)}), nil
}

// getTask answers the Task with its Attachments and Time entries, unchanged.
func (e *endpoint) getTask(ctx context.Context, in getTaskInput) (outcome, *failure) {
	task, fail := e.api.get(ctx, taskPath(in.TaskID), nil)
	if fail != nil {
		return outcome{}, fail
	}

	attachments, fail := e.api.get(ctx, taskPath(in.TaskID)+attachmentsSuffix, nil)
	if fail != nil {
		return outcome{}, fail
	}

	entries, fail := e.api.get(ctx, taskPath(in.TaskID)+timeEntriesSuffix, nil)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{
		"task":        json.RawMessage(task.body),
		"attachments": json.RawMessage(attachments.body),
		"timeEntries": json.RawMessage(entries.body),
	}), nil
}

// getAttachment answers the image content of a file plus its metadata. It has
// no structuredContent (mcp.md 5).
func (e *endpoint) getAttachment(ctx context.Context, in getAttachmentInput) (outcome, *failure) {
	response, fail := e.api.get(ctx, attachmentsPath+strconv.FormatInt(in.AttachmentID, 10), nil)
	if fail != nil {
		return outcome{}, fail
	}

	contentType := response.header.Get("Content-Type")
	if contentType == "" {
		contentType = http.DetectContentType(response.body)
	}

	width, height := imageSize(response.body)

	metadata := map[string]any{
		"attachmentId": in.AttachmentID,
		"fileName":     attachmentFileName(response.header.Get("Content-Disposition")),
		"contentType":  contentType,
		"sizeBytes":    len(response.body),
		"width":        width,
		"height":       height,
	}

	text, err := canonicalJSON(metadata)
	if err != nil {
		return outcome{}, internalFailure()
	}

	return outcome{content: []sdk.Content{
		&sdk.ImageContent{Data: response.body, MIMEType: contentType},
		&sdk.TextContent{Text: string(text)},
	}}, nil
}

// getTimesheet answers the Timesheet body unchanged.
func (e *endpoint) getTimesheet(ctx context.Context, in getTimesheetInput) (outcome, *failure) {
	query := make(url.Values)

	if in.Week != nil {
		query.Set("week", *in.Week)
	}

	if in.ProjectID != nil {
		query.Set("projectId", strconv.FormatInt(*in.ProjectID, 10))
	}

	response, fail := e.api.get(ctx, "/api/v1/timesheet", query)
	if fail != nil {
		return outcome{}, fail
	}

	return structuredOut(map[string]any{"timesheet": json.RawMessage(response.body)}), nil
}

// boardPath is the Board route of one Project.
func boardPath(projectID int64) string {
	return projectsPath + "/" + strconv.FormatInt(projectID, 10) + boardSuffix
}

// searchPath is the Board search route of one Project.
func searchPath(projectID int64) string {
	return projectsPath + "/" + strconv.FormatInt(projectID, 10) + searchSuffix
}

// taskPath is the Task route of one Task.
func taskPath(taskID int64) string {
	return tasksPath + strconv.FormatInt(taskID, 10)
}

// attachmentFileName reads the RFC 8187 form of Content-Disposition
// (`inline; filename*=UTF-8”...`) the attachment answer carries (A-12).
func attachmentFileName(header string) string {
	const marker = "UTF-8''"

	index := strings.Index(header, marker)
	if index < 0 {
		return ""
	}

	name, err := url.PathUnescape(header[index+len(marker):])
	if err != nil {
		return ""
	}

	return name
}

// imageSize reads the pixel size of an image file without decoding it.
func imageSize(data []byte) (width, height int) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}

	return config.Width, config.Height
}
