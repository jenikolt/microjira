# 017 — Attachments

## Context

P-11 lets the Owner attach images to a Task: from the editor (paste, drop, toolbar; the image is inserted at the cursor) and from the «Вложения» panel. 006 left `uploadAttachment`, `listAttachments`, `getAttachmentFile`, `deleteAttachment` as 501 stubs and registered `openapi3filter.FileBodyDecoder` for image parts (A-7); 011 and 013 send `attachmentCount = 0`; 013 has the Task builder in `internal/httpapi/tasks.go`, `deleteTask`, and `internal/markdown` (`CountChecklist`, `SearchText`); 010 has `deleteProject`. On the web, 016 built `createEditorExtensions`, `serializeDescription` (`web/src/features/editor/extensions.ts`) and `DescriptionEditor`; 015 built `useTaskAutosave` (`runExclusive`) and the modal with `descriptionFlushRef`. This task adds the `attachments` table, file storage under the data directory (A-12), the four operations, file cleanup, the startup sweep, real counts, editor image upload and the Attachments panel with lightbox. Later: 021 makes the panel read-only for Archived Tasks through the same `archivedAt` check, 027 backs the files up, 028 seeds images.

## Goal

The Owner adds, views and deletes image Attachments, and the Description shows uploaded images inline.

## Dependencies

- 016 is `done` (and through it 015, 014, 013, 011, 010, 009, 007, 006, 002). Assumed facts:
  - Migrations `00001`–`00004` exist; this one is `00005` (renumber per data-model.md "Migration order" if taken).
  - `internal/httpapi/problem.go` (006) has typed errors for every A-7 code; `internal/httpapi/handler.go` (006) has `NewHandler`, the request validator and `validationErrorHandler`; `internal/httpapi/validation.go` (006) has `problemFromValidation` (D5 mapping); `internal/httpapi/stubs.go` (006) holds the four attachment stubs; `internal/httpapi/server.go` (006) has `Deps` and `New`; the `/api/v1` chain is session middleware (007) → request validator (006) → strict handler; `internal/app/handler.go` (001) builds the root handler and `internal/app/services.go` (007) holds `Services` / `NewServices`, run once at start before the server listens.
  - 013's Task builder `taskView(ctx, q, id)` in `internal/httpapi/tasks.go` returns `apigen.Task` with `attachmentCount` 0.
  - Web: `createEditorExtensions({ placeholder })`, `serializeDescription(editor)`, `DescriptionEditor` props `{ task, autosave, flushRef }`, `toImageAlt` does not exist yet; `TaskModal.tsx` owns `descriptionFlushRef`; ru.ts has `editor.image`, `common.delete`, `common.cancel`, `common.close`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions.

## In scope

- Migration `00005_attachments`, sqlc queries, `internal/attachments` (staging, sniffing, limits, commit, open, remove, sweep), `internal/markdown` attachment helpers.
- Operations `uploadAttachment`, `listAttachments`, `getAttachmentFile`, `deleteAttachment`; upload body limit; real `attachmentCount` in `getBoard` and every Task; file cleanup after `deleteTask` and `deleteProject`; startup sweep.
- Web: editor image upload (toolbar, paste, drop) with Mantine's dimmed + spinner placeholder, 3 parallel uploads, client checks, P-11 messages; saves skip unfinished uploads; «Вложения» panel with «Добавить», sizes, delete popover, lightbox.

## Out of scope

- Archived banner and read-only modal — 021 (the panel already hides its actions when `archivedAt !== null`).
- Moving Attachments with a Task to another Project — 022 (files are keyed by Task id, nothing moves).
- Backups — 027; seed images — 028.

## Files

| Path | Action | Purpose |
|---|---|---|
| `go.mod`, `go.sum` | modify | `golang.org/x/image v0.47.0` |
| `internal/db/migrations/00005_attachments.sql` | create | table + index (verbatim DDL) |
| `internal/db/queries/attachments.sql` | create | queries below |
| `internal/attachments/store.go` | create | `Store`, `Stage`, `Commit`, `Discard`, `Open`, `RemoveFile`, `RemoveTaskDir`, `Sweep`, `SanitizeFileName` |
| `internal/attachments/store_test.go` | create | storage tests |
| `internal/markdown/attachments.go` | create | `RemoveAttachmentImages`, `ContainsAttachmentImage` |
| `internal/markdown/attachments_test.go` | create | table tests |
| `internal/httpapi/attachments.go` | create | 4 handlers, `contentDisposition`, `LimitUploadBody` |
| `internal/httpapi/attachments_test.go` | create | API tests |
| `internal/httpapi/harness_test.go` | modify | `dataDir string` (the temp dir passed as `Config.DataDir` to the services and the root handler of `internal/app`) |
| `internal/httpapi/tasks.go` | modify | real `AttachmentCount` in `taskView`; `RemoveTaskDir` after `deleteTask` commits |
| `internal/httpapi/board.go` | modify | real Card `AttachmentCount` |
| `internal/httpapi/projects.go` (010's file with `DeleteProject`) | modify | collect Task ids, remove dirs after commit |
| `internal/httpapi/stubs.go` | modify | delete the four attachment stubs |
| `internal/httpapi/handler.go` | modify | `*http.MaxBytesError` → 413 `payload_too_large` in `validationErrorHandler`; the upload route past the validator only if AC-6 `unregistered_part_type` needs it (Notes) |
| `internal/httpapi/server.go` | modify | `Deps.Attachments *attachments.Store`, kept on `Server` |
| `internal/app/services.go` | modify | `Services.Attachments`: one `*os.Root` on the data dir (`os.OpenRoot`; reuse one if it exists), `attachments.New`, startup `Sweep` in `NewServices`; close the root on shutdown |
| `internal/app/handler.go` | modify | pass `Attachments` into `httpapi.Deps`; wrap the `/api/v1` handler in `LimitUploadBody` (outside the validator) |
| `web/src/features/attachments/uploadRules.ts` | create | checks, limiter, size format, alt, messages |
| `web/src/features/attachments/uploadRules.test.tsx` | create | unit tests (Russian strings) |
| `web/src/features/attachments/useAttachmentUpload.ts` | create | upload through the shared limiter |
| `web/src/features/attachments/AttachmentsPanel.tsx` | create | panel, tile, delete popover |
| `web/src/features/attachments/AttachmentLightbox.tsx` | create | full-size modal |
| `web/src/features/attachments/AttachmentsPanel.test.tsx` | create | panel tests |
| `web/src/features/editor/extensions.ts` | modify | upload variant of `Image`; `serializeDescription` skips unfinished uploads |
| `web/src/features/editor/DescriptionEditor.tsx` | modify | upload handlers, toolbar button, attachments refresh after save |
| `web/src/features/editor/DescriptionEditor.test.tsx` | modify | upload tests |
| `web/src/features/task/TaskModal.tsx` | modify | place `AttachmentsPanel` |
| `web/src/test/msw/handlers.ts` | modify | default `http.get('/api/v1/tasks/:taskId/attachments', () => HttpResponse.json([]))` (Part D, Step 16) |
| `web/src/i18n/ru.ts` | modify | strings below |

Generated (do not edit): `internal/db/store/attachments.sql.go`, `internal/db/store/models.go` (sqlc).

## Contracts

### API

Schemas: `api/openapi.yaml#/components/schemas/Attachment`, `AttachmentUpload`, `Task`, `Problem`. Constants: `MaxFileBytes = 10 << 20`, `MaxBodyBytes = MaxFileBytes + 64 << 10`, `MaxSide = 20000`, `MaxPixels = 50_000_000`, `MaxPerTask = 100`.

- `uploadAttachment` — `POST /api/v1/tasks/{taskId}/attachments`, `multipart/form-data`, part `file` (P-10, P-11, P-13, A-12). Order: Task missing → 404 `not_found`; Archived → 409 `task_archived`; ≥ 100 Attachments → 409 `too_many_attachments`; read parts until the first named `file` (skip others), none → 400 `validation_failed` `errors.file = required`; `Stage`: file over 10 MiB → 413 `payload_too_large`; sniffed type (first 512 bytes, `http.DetectContentType`) not `image/png|jpeg|gif|webp` or `image.DecodeConfig` fails → 415 `unsupported_media_type`; a side > 20 000 px or width × height > 50 000 000 → 422 `image_too_large`. Then one transaction: re-check Archived and the count, insert (`file_name` = `SanitizeFileName(part.FileName(), ext)`, sniffed `content_type`, `ext` `png|jpg|gif|webp`, size, width, height, `created_at` = clock ms), `Commit` (rename into `attachments/<taskId>/<id>.<ext>`), commit; any failure removes the staged or renamed file. The part's file name extension and `Content-Type` are ignored. Task `version` and `updated_at` do not change. 201 `Attachment` with `url` `/api/v1/attachments/<id>` and `usedInDescription` = `ContainsAttachmentImage(description, id)`.
- Body limit (A-12): `LimitUploadBody` wraps the request validator for `POST` paths matching `^/api/v1/tasks/\d+/attachments$`: `Content-Length` > `MaxBodyBytes` → 413 at once; else `r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)`. The 006 validation error handler maps an error that `errors.As` finds as `*http.MaxBytesError` to 413 `payload_too_large`.
- `listAttachments` — `GET /api/v1/tasks/{taskId}/attachments` (P-11). Task missing → 404. 200: array oldest first (`created_at`, then `id`), `[]` when none; `usedInDescription` per row from the current Description. Archived Tasks list too.
- `getAttachmentFile` — `GET /api/v1/attachments/{attachmentId}` (P-10, P-11, A-12). Row missing → 404; file missing → 404 + warn log with the id. 200: the generated response type of the row's `content_type`, body = the open file (closed after writing), `Content-Length`, `Cache-Control: private, max-age=31536000, immutable`, `Content-Disposition: inline; filename*=UTF-8''<name>` (RFC 8187: keep `A–Z a–z 0–9 ! # $ & + - . ^ _ \` | ~`, percent-encode every other UTF-8 byte as `%XX` upper-case); `X-Content-Type-Options: nosniff` comes from 007's headers. The handler's `Cache-Control` must win over any API-wide `no-store`.
- `deleteAttachment` — `DELETE /api/v1/attachments/{attachmentId}` (P-11, P-13, P-15). One transaction: row missing → 404; Task Archived → 409 `task_archived`; delete the row; `newDesc = RemoveAttachmentImages(description, id)`; always `RewriteTaskDescription` with `newDesc` (unchanged when the image was not used): `search_text` = `SearchText(title, newDesc)`, checklist counts from `CountChecklist(newDesc)`, `version + 1`, `updated_at` = now (api/openapi.yaml deleteAttachment: "the Task gets a new `version`"; A-12). Commit, then `RemoveFile` (errors only logged). 200: the full Task from `taskView` with the new `version`.
- `getBoard` Cards and every `Task`: `attachmentCount` = number of rows of the Task.
- `deleteTask` / `deleteProject`: after the transaction commits, `RemoveTaskDir(taskId)` for the deleted Task(s) (Task ids of a Project are read inside its transaction before the delete). Errors only logged.
- All: 401 `unauthorized`, 500 `internal`.

### Database

`internal/db/migrations/00005_attachments.sql` (goose annotation, then the DDL verbatim from data-model.md):

```sql
-- +goose Up
CREATE TABLE attachments (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id      INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  file_name    TEXT    NOT NULL,          -- original name, sanitized for display only
  content_type TEXT    NOT NULL CHECK (content_type IN ('image/png','image/jpeg','image/gif','image/webp')),
  ext          TEXT    NOT NULL CHECK (ext IN ('png','jpg','gif','webp')),
  size_bytes   INTEGER NOT NULL,
  width        INTEGER NOT NULL,
  height       INTEGER NOT NULL,
  created_at   INTEGER NOT NULL
);
CREATE INDEX attachments_task ON attachments(task_id);
```

`internal/db/queries/attachments.sql`:

| Name | Kind | SQL |
|---|---|---|
| `InsertAttachment` | `:one` | `INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING *` |
| `GetAttachment` | `:one` | `SELECT * FROM attachments WHERE id = ?` |
| `ListAttachmentsByTask` | `:many` | `SELECT * FROM attachments WHERE task_id = ? ORDER BY created_at, id` |
| `CountAttachmentsByTask` | `:one` | `SELECT COUNT(*) FROM attachments WHERE task_id = ?` |
| `DeleteAttachment` | `:exec` | `DELETE FROM attachments WHERE id = ?` |
| `ListProjectAttachmentCounts` | `:many` | `SELECT a.task_id, COUNT(*) AS attachment_count FROM attachments AS a JOIN tasks AS t ON t.id = a.task_id WHERE t.project_id = ? GROUP BY a.task_id` |
| `ListAllAttachmentRefs` | `:many` | `SELECT id, task_id, ext FROM attachments` |
| `GetTaskForAttachment` | `:one` | `SELECT id, title, description, archived_at FROM tasks WHERE id = ?` |
| `RewriteTaskDescription` | `:exec` | `UPDATE tasks SET description = ?, search_text = ?, checklist_total = ?, checklist_done = ?, version = version + 1, updated_at = ? WHERE id = ?` |
| `ListTaskIDsByProject` | `:many` | `SELECT id FROM tasks WHERE project_id = ?` |

### Storage (`internal/attachments`, A-5, A-12)

- `New(root *os.Root, clk clock.Clock, log *slog.Logger) *Store`; all paths are relative to the data-dir root; no `os.Open` outside it.
- `Stage(r io.Reader) (*Staged, error)` (`Staged{TmpName, ContentType, Ext string; Size int64; Width, Height int}`): `MkdirAll("tmp")`; file `tmp/upload-<16 hex, crypto/rand>.part` with `O_CREATE|O_EXCL|O_WRONLY`, mode 0600; read up to 512 bytes, sniff, write them and copy the rest with `io.CopyN(…, MaxFileBytes+1-len)`; more than `MaxFileBytes` or an `*http.MaxBytesError` → `ErrTooLarge`; close; reopen for `image.DecodeConfig` (decoders `image/png`, `image/jpeg`, `image/gif`, `golang.org/x/image/webp`), close; errors `ErrUnsupported`, `ErrImageTooLarge`; on any error the temp file is removed.
- `Commit(st, taskID, id)`: `MkdirAll("attachments/<taskID>")`, `Rename(st.TmpName, "attachments/<taskID>/<id>.<ext>")`. `Discard(st)`, `RemoveFile(taskID, id, ext)`, `RemoveTaskDir(taskID)` (`RemoveAll`) never fail the request.
- `SanitizeFileName(name, ext)`: part after the last `/` or `\`; remove control characters (C0, C1, U+2028, U+2029); trim spaces; at most 200 code points; empty → `image.<ext>`.
- `Sweep(known map[string]bool)` (keys `<taskId>/<id>.<ext>`): walk `attachments/` through `root.FS()` (absent → nothing); a file not in `known` with a modification time older than now − 1 h → remove; then remove empty Task directories; each `known` key without a file → one warn log line with the id; files `tmp/upload-*.part` older than 1 h → remove. Errors are logged. `internal/app` calls it once at start after migrations, with keys from `ListAllAttachmentRefs`, before the HTTP server listens.

### Markdown helpers (`internal/markdown`, A-13)

- Image pattern: `!\[(?:\\.|[^\]\\\n])*\]\(/api/v1/attachments/(\d+)(?:\s+"(?:\\.|[^"\\\n])*")?\)`, matching only when the captured id equals `id` exactly (5 ≠ 15 ≠ 51). Lines inside fenced code blocks (``` or `~~~`, the fence rule of `CountChecklist`) are never touched.
- `RemoveAttachmentImages(md string, id int64) string`: removes every match; a line that had a match and is now blank is removed with its newline.
- `ContainsAttachmentImage(md string, id int64) bool`: true when a match exists outside fences.

### UI

Frames (brief §13): `50-task-modal` («Вложения» with two thumbnails), `51-task-modal-checklist` (image in the Description), `56-task-lightbox`, `22-board-renovation` (Card «3»). Brief 8.1 «Вложения», 8.4, 9.14.

Strings (add to `web/src/i18n/ru.ts`):

| Key | String | Source |
|---|---|---|
| `attachments.title` | «Вложения» | P-15 |
| `attachments.add` | «Добавить» | P-11 |
| `attachments.deleteConfirm` | «Удалить вложение?» | brief 12.2 |
| `attachments.usedInDescription` | «Изображение используется в описании и будет удалено оттуда» | P-11 |
| `attachments.errors.tooBig` | «Файл больше 10 МБ» | P-11 |
| `attachments.errors.unsupported` | «Формат не поддерживается. Можно PNG, JPEG, GIF, WebP» | P-11 |
| `attachments.errors.imageTooLarge` | «Изображение слишком большое» | P-11 |
| `attachments.errors.failed` | «Не удалось загрузить изображение» | P-11 |
| `attachments.sizeKb` / `attachments.sizeMb` | «{value} КБ» / «{value} МБ» | brief 12.2 |

**uploadRules.ts** (pure): `IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']`; `MAX_IMAGE_BYTES = 10 * 1024 * 1024`; `checkImageFile(file): 'unsupported' | 'tooBig' | null` (type first, then size); `class UploadError extends Error { code: 'unsupported' | 'tooBig' }`; `createLimiter(max)` → `{ run<T>(fn: () => Promise<T>): Promise<T> }` (FIFO, at most `max` running); `formatFileSize(bytes)`: below 1 048 576 → «{value} КБ» with `value = min(1023, max(1, round(bytes / 1024)))`; else «{value} МБ» with one decimal and a comma (`(bytes / 1048576).toFixed(1)` with `.` → `,`); `toImageAlt(name)` removes `[`, `]`, `\`, `\r`, `\n`; `uploadErrorMessage(error)`: `UploadError` `tooBig` / `unsupported` and `ApiError` codes `payload_too_large` → «Файл больше 10 МБ», `unsupported_media_type` → «Формат не поддерживается. Можно PNG, JPEG, GIF, WebP», `image_too_large` → «Изображение слишком большое»; `too_many_attachments`, `task_archived`, `not_found` → the 006 message for the code; anything else → «Не удалось загрузить изображение».

**useAttachmentUpload**(`task`) → `{ uploadFile(file: File): Promise<Attachment>; pending: number }`: `checkImageFile` (throw `UploadError`), then a module-level `createLimiter(3)` shared by the editor and the panel runs the generated `uploadAttachment(task.id, { file })`; success invalidates `getListAttachmentsQueryKey(task.id)`, `getGetTaskQueryKey(task.id)`, `getGetBoardQueryKey(task.projectId)` (A-14.3). No `data:` URL is ever created (P-10).

**Editor** (A-14.7): `createEditorExtensions({ placeholder, upload? })`; with `upload` the image extension is `getUploadImageExtension(Image.configure({ inline: false, allowBase64: false }), upload)` (or the `inline` value 016 recorded). `DescriptionEditor` passes `onImageUpload: async (file) => { const a = await uploadFile(file); return { src: a.url, alt: toImageAlt(a.fileName) }; }` and `onImageUploadError: (_file, error) => notifications.show({ color: 'red', icon: <TriangleAlert size={16} />, message: uploadErrorMessage(error) })` (one notification per file, brief 8.1); handlers read the latest closure through a ref so the extension list is built once per Task. Toolbar group [Link, TableInsert] gets `RichTextEditor.ImageUpload` (`accept="image/png,image/jpeg,image/gif,image/webp"`, Lucide `ImageIcon` 16, `disabled` while `task.attachmentCount >= 100`, P-11, brief 8.1) after TableInsert. A paste or drop at 100 Attachments still posts and gets 409 `too_many_attachments` («Не больше 100 вложений» through `uploadErrorMessage`). While uploading, Mantine shows the blob preview dimmed with a spinner; a failed image is removed after Mantine's 3 s (P-10). `serializeDescription(editor)` becomes `normalizeMarkdown(editor.markdown.serialize(stripTransientImages(editor.getJSON())))`, where `stripTransientImages` removes `image` nodes with `attrs.uploading === true`, `attrs.uploadError === true`, or a `src` starting with `blob:`. After every successful Description save, invalidate `getListAttachmentsQueryKey(task.id)` (`usedInDescription` changes).

**AttachmentsPanel** (props `{ task: Task; autosave: TaskAutosave; flushDescription: () => void }`; brief 8.1): header row: h3 «Вложения» (14/20 600) and at its right a `FileButton` (`multiple`, `accept` = the four types) with Button «Добавить» (compact-sm, subtle, `Plus` 16), plus a `Loader` size xs while `pending > 0`; «Добавить» is disabled while `task.attachmentCount >= 100` (P-11, brief 8.1); each chosen file → `uploadFile`, errors → `notifications.show({ color: 'red', icon: <TriangleAlert size={16} />, message: uploadErrorMessage(error) })`, one per file. List (`useListAttachments(task.id)`): `SimpleGrid cols={2} spacing={8}`; tile = `UnstyledButton` (aria-label = file name, opens the lightbox) with `AspectRatio ratio={3 / 2}` + `Image` (`src = url`, `alt = fileName`, radius 4, `fit="cover"`, 1 px `var(--mj-border)`), file name 12/18 one line ellipsis, size 11/16 dimmed. Trash `ActionIcon` size sm (`Trash` 14, aria-label «Удалить») in the top right corner, shown on hover and focus-within (`useHover`, `useFocusWithin`) and always when `(hover: none)` matches. No tiles → nothing under the header. `task.archivedAt !== null` → no «Добавить», no trash (brief 8.1).

Delete (brief 9.14): `Popover` at the trash icon, width 260: «Удалить вложение?» (13/20); when `usedInDescription` also «Изображение используется в описании и будет удалено оттуда» (12/18 dimmed); Buttons compact-sm «Отмена» (default), «Удалить» (filled, red). Confirm → `flushDescription()` → `autosave.runExclusive(() => deleteAttachment(id))` → `setQueryData(getGetTaskQueryKey(task.id), task)`, invalidate attachments and Board; 016's sync rule then reloads the Description without the image. Errors → notification with the 006 message.

**AttachmentLightbox** (brief 8.4): `Modal` size `auto`, `centered`, `title` = file name (12/18), `closeButtonProps={{ 'aria-label': t('common.close') }}`; body `img` (`max-width: 90vw`, `max-height: 80vh`, `object-fit: contain`, body background).

Placement: in 015's «Вложения» comment slot: right pane after the «Время» slot, mobile after «Время» (P-15 order, brief 8.3). `flushDescription = () => descriptionFlushRef.current?.()`.

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — schema, storage, Markdown helpers | 1–5 | AC-2, AC-3, AC-4 | 7 (`go.mod`, migration, `attachments.sql`, `store.go` + test, `markdown/attachments.go` + test) |
| B — API | 6–10 | AC-1, AC-5–AC-10, AC-15 | 11 (`httpapi/attachments.go` + test, `harness_test.go`, `tasks.go`, `board.go`, `projects.go`, `stubs.go`, `httpapi/handler.go`, `server.go`, `app/services.go`, `app/handler.go`) |
| C — editor upload | 11–15 | AC-11, AC-12, AC-13, AC-17 | 7 (`ru.ts`, `uploadRules.ts` + test, `useAttachmentUpload.ts`, `extensions.ts`, `DescriptionEditor.tsx` + test) |
| D — Attachments panel | 16–18 | AC-14, AC-16, AC-18 | 5 (`AttachmentLightbox.tsx`, `AttachmentsPanel.tsx` + test, `TaskModal.tsx`, `msw/handlers.ts`) |

- After A: the `attachments` table, the queries, `internal/attachments` and the Markdown helpers exist with their tests; the four operations still answer 501; `go tool task verify` is green.
- After B: the API is complete (upload, list, file, delete, counts, cleanup, sweep, body limit); `go tool task verify` is green.
- After C: the editor uploads images (toolbar, paste, drop) and never saves unfinished uploads; `go tool task verify` is green.
- After D: the «Вложения» panel with delete popover and lightbox; screenshots taken; `go tool task verify` is green.

## Steps

1. `go get golang.org/x/image@v0.47.0`.
2. Create `internal/db/migrations/00005_attachments.sql` and `internal/db/queries/attachments.sql`; run `go tool task gen`.
3. Create `internal/markdown/attachments.go` and `internal/markdown/attachments_test.go`.
4. Create `internal/attachments/store.go` and `internal/attachments/store_test.go` (images built in code: PNG / JPEG / GIF with the stdlib encoders, WebP from base64 `UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==` (1×1), oversized images as a PNG signature + IHDR chunk with a valid CRC (`hash/crc32`) and no pixel data).
5. Run the Part A Verify lines and `go tool task verify`; commit Part A.
6. Create `internal/httpapi/attachments.go` (handlers, `contentDisposition`, `LimitUploadBody`); delete the four stubs from `internal/httpapi/stubs.go`; add `Deps.Attachments` in `internal/httpapi/server.go`; map `*http.MaxBytesError` in `validationErrorHandler` (`internal/httpapi/handler.go`).
7. Real counts in `internal/httpapi/board.go` (one `ListProjectAttachmentCounts` per `getBoard`) and in `taskView` (`internal/httpapi/tasks.go`, `CountAttachmentsByTask`); `RemoveTaskDir` after `deleteTask` (`tasks.go`) and `deleteProject` (`projects.go`) commit.
8. Wire `internal/app/services.go` (data-dir `*os.Root`, `attachments.New`, startup `Sweep`) and `internal/app/handler.go` (`httpapi.Deps.Attachments`, `LimitUploadBody` outside the validator). In `internal/httpapi/harness_test.go`, add the field `dataDir string`: the harness passes its temp dir as `Config.DataDir` to `NewServices` (007) and the root handler, so `NewServices` opens the root on that dir and the harness and `serve` share the wiring (if the harness builds its services without `NewServices`, make it call `NewServices`; record it under Decisions).
9. Create `internal/httpapi/attachments_test.go` (006 harness `newTestAPI`, logged in since 007: real router, temp DB, fake clock; files checked under `a.dataDir`; the image builders of Step 4 copied into a test helper of this package). Archive a Task with `moveTask` into the Final column + `UPDATE tasks SET archived_at = ?`.
10. Run the Part B Verify lines and `go tool task verify`; commit Part B.
11. Add the strings to `web/src/i18n/ru.ts` (Part D adds no key); create `web/src/features/attachments/uploadRules.ts` and `uploadRules.test.tsx`.
12. Create `web/src/features/attachments/useAttachmentUpload.ts`.
13. Update `web/src/features/editor/extensions.ts` and `web/src/features/editor/DescriptionEditor.tsx` (upload handlers, the `ImageUpload` control disabled at 100 Attachments, red notifications).
14. Extend `web/src/features/editor/DescriptionEditor.test.tsx` with the tests of AC-12, AC-13 and AC-17 (003's render helper, D9).
15. Run the Part C Verify lines and `go tool task verify`; commit Part C.
16. Create `web/src/features/attachments/AttachmentLightbox.tsx` and `web/src/features/attachments/AttachmentsPanel.tsx`; place the panel in 015's «Вложения» slot of `web/src/features/task/TaskModal.tsx`. In `web/src/test/msw/handlers.ts` add to `defaultHandlers` `http.get('/api/v1/tasks/:taskId/attachments', () => HttpResponse.json([]))`: 015's `TaskModal.test.tsx` has no `listAttachments` handler, and MSW runs with `onUnhandledRequest: 'error'`; `server.use` in `AttachmentsPanel.test.tsx` overrides it.
17. Create `web/src/features/attachments/AttachmentsPanel.test.tsx` with the tests of AC-14 and AC-18 (003's render helper, D9).
18. Run the Part D Verify lines and `go tool task verify`; take the AC-16 screenshots; write the Report.

## Acceptance criteria

- AC-1: after migrations, inserting a row with `content_type` `image/bmp` or `ext` `jpeg` fails (CHECK), and `deleteTask` removes the Task's rows (cascade). Proof: `internal/httpapi/attachments_test.go` `TestAttachmentsSchema`.
- AC-2: `RemoveAttachmentImages` removes `![a](/api/v1/attachments/5)` and `![a](/api/v1/attachments/5 "t")`, keeps `/attachments/15` and `/attachments/51`, keeps images inside a fenced block, drops a line left blank, keeps the rest of a line; `ContainsAttachmentImage` agrees. Proof: `internal/markdown/attachments_test.go` `TestRemoveAttachmentImages`, `TestContainsAttachmentImage`.
- AC-3: `Stage` accepts PNG, JPEG, GIF, WebP with their sizes; rejects text (`ErrUnsupported`), 10 MiB + 1 byte (`ErrTooLarge`), 20 001 × 1 and 8 000 × 7 000 (`ErrImageTooLarge`), and leaves no file in `tmp/` after an error. Proof: `internal/attachments/store_test.go` `TestStage`.
- AC-4: `SanitizeFileName` strips paths and control characters and falls back to `image.<ext>`; `Sweep` removes an unknown file older than 1 h, keeps a newer one and every known file, removes old `tmp/upload-*.part`. Proof: `TestSanitizeFileName`, `TestSweep`.
- AC-5: upload of a PNG sent as `application/octet-stream` named `x.txt` returns 201 with `contentType` `image/png`, `url` `/api/v1/attachments/<id>`, the file at `<a.dataDir>/attachments/<taskId>/<id>.png`, and the Task `version` unchanged. Proof: `internal/httpapi/attachments_test.go` `TestUploadAttachment/png`.
- AC-6: text bytes → 415; 10 MiB + 1 byte file → 413; `Content-Length` above the limit → 413; 20 001 px → 422; no `file` part → 400 `errors.file = required`; unknown Task → 404; Archived → 409 `task_archived`; the 101st → 409 `too_many_attachments`; PNG bytes in a part with `Content-Type: image/bmp` → 201 `image/png`, text bytes with `Content-Type: image/svg+xml` → 415 (the client MIME type is ignored, api/openapi.yaml `uploadAttachment`). Proof: `TestUploadAttachment` subtests `unsupported`, `too_large`, `content_length_limit`, `image_too_large`, `missing_file`, `not_found`, `archived`, `limit_100`, `unregistered_part_type`.
- AC-7: list is oldest first, `[]` when empty, and `usedInDescription` is true only for the image in the Description. Proof: `TestListAttachments`.
- AC-8: the file endpoint returns the bytes, `Content-Type: image/png`, `Cache-Control: private, max-age=31536000, immutable`, `Content-Disposition: inline; filename*=UTF-8''%D0%BA%D1%80%D0%B0%D0%BD.png` for «кран.png»; unknown id and a missing file give 404. Proof: `TestGetAttachmentFile`.
- AC-9: deleting a used Attachment removes its image from the Description, bumps `version`, updates `search_text`, deletes the file; deleting an unused one also bumps `version` and keeps the Description; Archived → 409; unknown → 404. Proof: `TestDeleteAttachment`.
- AC-10: `getBoard` and `getTask` report `attachmentCount` 2 after two uploads; `deleteTask` and `deleteProject` remove `<a.dataDir>/attachments/<taskId>/`. Proof: `TestAttachmentCountsAndCleanup`.
- AC-11: `checkImageFile`, `createLimiter(3)` (never more than 3 running), `formatFileSize(24576)` = «24 КБ», `formatFileSize(1258291)` = «1,2 МБ», `toImageAlt('a[1].png')` = `a1.png`, and `uploadErrorMessage` for each code. Proof: `web/src/features/attachments/uploadRules.test.tsx`.
- AC-12: choosing a PNG through the toolbar button posts it and the saved Description contains `![кран.png](/api/v1/attachments/42)`; a save during the upload contains no `blob:`; six files run at most three requests at once; the same file twice creates two Attachments (P-11). Proof: `web/src/features/editor/DescriptionEditor.test.tsx` "image upload", "pending upload is not saved", "three parallel uploads", "same image twice".
- AC-13: an 11 MB file shows a red notification «Файл больше 10 МБ» and sends nothing; a 415 answer shows «Формат не поддерживается. Можно PNG, JPEG, GIF, WebP» and the placeholder disappears. Proof: `DescriptionEditor.test.tsx` "upload errors".
- AC-14: the panel shows names and sizes, «Добавить» uploads without changing the Description, the popover shows the P-11 text for a used image, confirm flushes the Description and sends DELETE, the thumbnail opens the lightbox titled with the file name, and an Archived Task has no «Добавить» and no trash. Proof: `web/src/features/attachments/AttachmentsPanel.test.tsx` "lists and adds", "delete with popover", "lightbox", "archived is read-only".
- AC-15: the Card of a Task with Attachments shows the paperclip count. Proof: `TestAttachmentCountsAndCleanup` (API) + `web/src/features/board/Card.test.tsx` "meta row items" (014).
- AC-16 (visual): the Report has screenshots matching `50-task-modal` («Вложения» grid), `51-task-modal-checklist` (inline image) and `56-task-lightbox`, desktop light, with images uploaded by hand (seed is 028, D15).
- AC-17: with `attachmentCount` 100 the editor control «Вставить изображение» is disabled. Proof: `DescriptionEditor.test.tsx` "image control disabled at 100".
- AC-18: with `attachmentCount` 100 «Добавить» is disabled; a failed «Добавить» upload shows one red notification per file. Proof: `AttachmentsPanel.test.tsx` "add disabled at 100", "add errors".

## Verify

After Part A:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/markdown RUN=TestRemoveAttachmentImages
go tool task test:go:one PKG=./internal/markdown RUN=TestContainsAttachmentImage
go tool task test:go:one PKG=./internal/attachments RUN=Test
go tool task verify
```

After Part B:

```
go tool task gen:check
go tool task test:go:one PKG=./internal/httpapi RUN=Attachment
go tool task verify
```

After Part C:

```
go tool task test:web:one FILE=src/features/attachments/uploadRules.test.tsx
go tool task test:web:one FILE=src/features/editor/DescriptionEditor.test.tsx
go tool task verify
```

After Part D:

```
go tool task test:web:one FILE=src/features/attachments/AttachmentsPanel.test.tsx
go tool task test:web:one FILE=src/features/task/TaskModal.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- The four operations no longer return 501; no Card or Task carries a placeholder `attachmentCount`.
- The migration DDL is byte-identical to data-model.md below the goose annotation.
- All file access goes through the data-dir `*os.Root` (A-5); tests close every file and DB handle in `t.Cleanup` (Windows).

## Notes for the worker

- Work the Parts in order without asking (D1); one commit per Part.
- `deleteAttachment` always bumps `version` (api/openapi.yaml, A-12), also for an image the Description does not show; `uploadAttachment` never does.
- Windows: close the staged file before `Rename` or `Remove`; `os.Root.MkdirAll`, `Rename`, `RemoveAll` need Go ≥ 1.25 (the toolchain is 1.27.2).
- `http.DetectContentType` recognizes WebP (checked: the base64 above sniffs as `image/webp` and decodes as 1×1 with `golang.org/x/image/webp`).
- kin-openapi reads the whole multipart body during validation; that is why the limit wraps the validator. A part with an unregistered `Content-Type` (for example `image/bmp`, `image/svg+xml`, `application/pdf`) may get 400 from the validator (A-7 registers only image types and `application/octet-stream`), which breaks the contract's "ignores the client MIME type" (AC-6 `unregistered_part_type`). If the validator answers 400 there, route `POST /api/v1/tasks/{taskId}/attachments` past the request validator inside `NewHandler` (`handler.go`; the handler already checks the file, 404, 409, 413, 415 and 422; `LimitUploadBody` still wraps it) and record this under Decisions.
- Check that the generated strict response closes an `io.ReadCloser` body; if not, wrap the file so it is closed after the copy.
- Mantine 9.7.2 upload extension: it inserts a node with a `blob:` `src` and `uploading: true` before calling `onImageUpload`, calls it for every file at once (hence the limiter), and on failure marks `uploadError` and deletes the node after 3000 ms. Pasted HTML `data:` images are passed to `onImageUpload` as files; only if Mantine cannot convert a `data:` URL does it keep it (accepted edge case; record in the Report if seen).
- jsdom lacks `URL.createObjectURL` / `revokeObjectURL`: stub them in the editor tests (`vi.fn(() => 'blob:test')`).
- Lucide `Image` collides with Tiptap `Image`: import `ImageIcon` from `lucide-react`.
- Do not build the Archived banner, project moves, backups or seed here.
