# MCP endpoint (phase M)

The Agent surface of product.md P-30 (ADR 0009): the MCP server that the binary serves at `/mcp`. Task 081 builds it. This file is the oracle for the tools, the same way `api/openapi.yaml` is the oracle for the REST API. The REST operations it names are in `api/openapi.yaml`, and the token operations are in `docs/spec/api-planned.md` (phase M).

## 1. Endpoint and transport

- `/mcp` on the HTTP listener of `serve` (A-5). It is outside `/api/v1` and outside the OpenAPI contract. The library is `github.com/modelcontextprotocol/go-sdk` (A-2), with `mcp.NewStreamableHTTPHandler` and the Streamable HTTP transport.
- Options: `Stateless: true` (no MCP session, so a restart drops nothing) and `JSONResponse: true` (one JSON answer per request, no SSE stream; the server never starts a message). `DisableLocalhostProtection: true`: a reverse proxy on the same host connects from 127.0.0.1 with the public `Host`, which the default check refuses with 403. The bearer token already stops DNS rebinding, because a page in a browser does not have it.
- Server info: name `microjira`, version = the Instance version (`getMeta`). Capabilities: tools only, with no resources, prompts, sampling or logging.
- Request body limit on `/mcp`: 16 MiB. A 10 MiB image in base64 inside the JSON-RPC envelope is about 13.4 MiB.
- `/.well-known/*` answers a JSON 404 Problem and never the SPA `index.html`. After a 401, an MCP client may look there for OAuth metadata, and an HTML answer would confuse it.

## 2. Authentication

- Header `Authorization: Bearer <value>`, where the value is an Agent token (`mj_` + 43 base64url characters). The server hashes it with SHA-256 and looks up `agent_tokens.token_hash` in constant time against the stored hash, the same way it checks sessions.
- `/mcp` ignores the session cookie, and `/api/v1` ignores the bearer header. An Agent token never opens the REST API, and a session never opens `/mcp`.
- No header, a malformed header, or an unknown or revoked token: 401 `application/problem+json` with code `unauthorized` and `WWW-Authenticate: Bearer`.
- Throttle (A-8): every 401 of `/mcp` counts as one failure of the login throttle, per client IP and globally. While the client IP is throttled, `/mcp` answers 429 `too_many_attempts` with `Retry-After`, without checking the token. A request with a valid token trusts its client IP, as a completed login does.
- Each successful request sets `last_used_at` to now, at most once a minute per token (a write only when the stored value is a minute or more old).
- The token value, the `Authorization` header and the tool arguments are never logged (A-8, A-17). The access log line of `/mcp` adds `agentTokenId` and, for `tools/call`, the tool name.

## 3. How a tool runs

- Each tool calls one or more REST operations of `api/openapi.yaml` in-process: it builds an `http.Request` for the operation and serves it through the `/api/v1` handler chain below the session check, so the request validator, the strict server and the Problem mapping are the ones the web app gets. No tool writes to the database by any other path. The CSRF check (A-8) does not apply to these inner requests: they never leave the process.
- Arguments: a JSON object, validated against the tool's input schema (go-sdk derives it from the Go input type). Field names and value formats are those of the REST API: camelCase, int64 ids, `YYYY-MM-DD` dates, `HH:mm` times, whole minutes (A-7).
- Success: `structuredContent` is the output object of the table in section 5, and one text content holds the same object as compact JSON. The output objects are made of REST response bodies, unchanged.
- Failure: a REST Problem becomes a tool result with `isError: true` and one text content, the JSON `{"code", "status", "title", "errors"?, "currentVersion"?}` of the Problem. An argument that breaks the input schema is refused the same way, with `code` `validation_failed`. The server sends no UI text (A-7). A protocol error (an unknown tool, malformed JSON-RPC) stays a JSON-RPC error.
- A tool that runs several operations stops at the first failure and reports it. A write that already succeeded is not undone, and the error text names it (for example `"created": {"taskId": 42}` in `create_task`).
- Tool annotations: `readOnlyHint: true` on the read tools; `destructiveHint: false` on every tool (nothing deletes); `idempotentHint: true` on `update_task`, `update_time_entry`, `complete_task`, `archive_task` and `restore_task`; `openWorldHint: false` on every tool.

## 4. Instructions

The `instructions` string of the server, verbatim:

```text
microjira is the Owner's personal task tracker. Words have fixed meanings:
- A Project has one Board: its Columns from left to right, each holding Tasks in order.
- A Column is Owner-named. A Final column marks its Tasks as Completed. A Column is never a "status".
- A Task has a Title, a Markdown Description (checklists are "- [ ]" lines), an optional Deadline
  (deadlineDate, optional deadlineTime), an Estimate and Time entries (minutes on a date).
- Archived Tasks are hidden from the Board; restore_task brings them back.
Rules:
- Read before you write: get_task returns "version". update_task needs it; when Title or Description
  changed meanwhile you get code "version_conflict": read the Task again, merge, retry.
- Find ids with list_projects, get_board and search_tasks; Tag ids for tagIds with list_tags.
  Never guess an id.
- get_day_plan shows the Day plan of a date: the Tasks whose planDate is that date.
- Nothing can be deleted through this server. To drop a Task, archive it.
- Dates are local dates of the Owner time zone. "Today" is the server's today, not yours.
- Images: add_attachment returns a Markdown image line; put it into the Description with update_task
  if the Owner wants the image shown there.
Answer the Owner in the language the Owner uses.
```

## 5. Tools

19 tools. "Calls" lists the REST operations in order. Every output is a JSON object; `Task`, `Board`, `Card` and the rest are the schemas of `api/openapi.yaml`.

| Tool | Input | Calls | Output |
|---|---|---|---|
| `list_projects` | — | `listProjects`; `getBoard` for each Project | `{projects: [{project: Project, columns: Column[]}]}`, sidebar order; `columns` in Board order |
| `create_project` | `name`, `description`?, `color`? (`ProjectCreate`) | `createProject`; `getBoard` | `{project: Project, columns: Column[]}`, the P-2 default Columns |
| `get_board` | `projectId` | `getBoard` | `{board: Board}` |
| `search_tasks` | `query` (1–200 characters), `projectId`? | per Project (one, or all in sidebar order): `searchTasks`, then `getBoard` | `{matches: [{projectId, projectName, columnId, columnName, card: Card}]}`; non-Archived Tasks only, as P-12; Project order, then Board order |
| `get_agenda` | — | `getAgenda` | `{agenda: <the getAgenda body>}` |
| `list_tags` | — | `listTags` | `{tags: Tag[]}`, name order |
| `get_day_plan` | `date`? (`YYYY-MM-DD`; default today in the Owner time zone) | `getDayPlan` | `{dayPlan: DayPlan}` |
| `get_task` | `taskId` | `getTask`, `listAttachments`, `listTimeEntries` | `{task: Task, attachments: Attachment[], timeEntries: TimeEntry[]}` |
| `create_task` | `projectId`, `columnId`?, `title`, then the optional `TaskPatch` fields without `version` | `getBoard` (only without `columnId`), `createTask`, then `updateTask` with the new `version` when any optional field is given | `{task: Task}` |
| `update_task` | `taskId`, `version`, the `TaskPatch` fields | `updateTask` | `{task: Task}` |
| `move_task` | `taskId`, `columnId`, `placement` (`start`, `end`, `after`; default `end`), `afterTaskId`? | `getTask`; `moveTask` when the Column is in the Task's Project, else `moveTaskToProject` (its placement as that operation defines it) | `{task: Task}` (a `getTask` after the move) |
| `complete_task` | `taskId` | `completeTask` | `{task: Task}` |
| `archive_task` | `taskId` | `archiveTask` | `{task: Task}` (`getTask` after it) |
| `restore_task` | `taskId` | `restoreTask` | `{task: Task}` (`getTask` after it) |
| `add_attachment` | `taskId`, `fileName` (1–255 characters), `dataBase64` (standard base64 of the file) | `uploadAttachment` (multipart, as the web app sends it) | `{attachment: Attachment, markdown: "![<fileName>](/api/v1/attachments/<id>)"}` |
| `get_attachment` | `attachmentId` | `getAttachmentFile` | an MCP image content (`data` base64, `mimeType` = the sniffed type) and a text content with `{attachmentId, fileName, contentType, sizeBytes, width, height}`; no `structuredContent` |
| `log_time` | `taskId`, `minutes`, `workDate`? (default: today in the Owner time zone), `note`? | `createTimeEntry` | `{timeEntry: TimeEntry, task: Task}` (`getTask` after it) |
| `update_time_entry` | `entryId`, `workDate`?, `minutes`?, `note`? (`TimeEntryPatch`) | `updateTimeEntry` | `{timeEntry: TimeEntry}` |
| `get_timesheet` | `week`? (ISO week `2026-W42`; default the current one), `projectId`? | `getTimesheet` | `{timesheet: <the getTimesheet body>}` |

Notes:

- `create_task` without `columnId` uses the first Column of the Project, the default of the «Новая задача» dialog (P-4), read from the Board. Where the new Task lands inside the Column is decided by `createTask`.
- Field limits, error codes and side effects (Completion through a Final column, Recurrence copies, Reminders after a Deadline change, auto-archive state) are those of the operations called. This file does not repeat them.
- A tool description (English, one to three sentences) names the operations it calls and the glossary terms of `CONTEXT.md`. An input field description copies the REST field description.

## 6. Not exposed

- Every `delete*` operation (Project, Column, Task, Attachment, Time entry, Tag, Day rule, Cycle data, Cycle period): P-30, an Agent deletes nothing.
- Columns (`createColumn`, `updateColumn`, `moveColumn`, `archiveColumn`), `updateProject`, `moveProject`.
- Settings, auth, Telegram, backup, Agent tokens.
- Tag writes (`createTag`, `updateTag`, `deleteTag`), Day rules, the Plan pool and the Plan operations other than `getDayPlan`, Plan drafts, Statistics, the Cycle and Conflicts. `update_task` still takes the `TaskPatch` fields `tagIds`, `importance`, `planDate` and `recurrence`, because they belong to the Task; `list_tags` and `get_day_plan` read what an Agent needs for them (G-1).

## 7. Connecting an Agent

The created dialog (P-30) shows the Claude Code command. `README.md` gets a section with it and with the config of the other clients:

```text
claude mcp add --transport http microjira <Адрес приложения>/mcp --header "Authorization: Bearer <token>"
```

For Codex and Cursor, task 081 writes the config from each client's documentation as of the task date and records the source in the Report.

## 8. Decisions

| # | Gap | Options | Recommended | Status |
|---|---|---|---|---|
| G-1 | Phases A–D are built, but the 17 tools follow the v1 scope the Owner approved in the planning session (2026-11-04, question Q8). `update_task` can set `tagIds`, yet no tool lists the Tags, so an Agent cannot turn a Tag name into an id. | (a) add `list_tags` (`listTags`, read only) and `get_day_plan` (`getDayPlan`, read only): 19 tools; (b) keep 17 and leave `tagIds` usable only with ids an Agent already saw in `get_task`; (c) add the full planning surface (Tags writes, Plan, drafts) | (a): two read-only tools make the existing `TaskPatch` fields usable, and add no write and no delete | decided: (a), the Owner, 2026-11-04; section 5 has the two tools |
