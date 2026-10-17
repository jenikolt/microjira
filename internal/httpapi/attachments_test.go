// attachments_test.go proves the Attachment API of P-10, P-11 and P-13 over the
// real router (AC-1, AC-5 to AC-10, AC-15): the table constraints and cascade,
// the upload that sniffs its own content and ignores the client type, the list,
// the served file, the delete that rewrites the Description, and the counts and
// the file cleanup of a Task and a Project.
package httpapi_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"microjira/internal/apigen"
)

// attachmentsURL is the path of the Attachments of one Task (A-7).
func attachmentsURL(taskID int64) string {
	return taskURL(taskID) + "/attachments"
}

// attachmentURL is the path of the image of one Attachment (A-7).
func attachmentURL(id int64) string {
	return "/api/v1/attachments/" + strconv.FormatInt(id, 10)
}

// uploadPart is one part of a multipart upload body.
type uploadPart struct {
	name        string
	fileName    string
	contentType string
	data        []byte
}

// pngBytes encodes one PNG image of the given size.
func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()

	var buffer bytes.Buffer

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 0x4d, G: 0xab, B: 0xf7, A: 0xff})

	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}

	return buffer.Bytes()
}

// pngHeader builds a PNG signature and IHDR chunk with a valid CRC and no pixel
// data, so an oversized image costs no memory.
func pngHeader(t *testing.T, width, height int) []byte {
	t.Helper()

	var buffer bytes.Buffer

	buffer.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})

	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], uint32(width))
	binary.BigEndian.PutUint32(ihdr[4:8], uint32(height))
	ihdr[8] = 8 // bit depth
	ihdr[9] = 6 // colour type RGBA

	chunk := append([]byte("IHDR"), ihdr...)
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(ihdr)))

	crc := make([]byte, 4)
	binary.BigEndian.PutUint32(crc, crc32.ChecksumIEEE(chunk))

	buffer.Write(length)
	buffer.Write(chunk)
	buffer.Write(crc)

	return buffer.Bytes()
}

// upload sends one multipart upload and answers the raw response.
func upload(t *testing.T, a *testAPI, taskID int64, parts ...uploadPart) apiResponse {
	t.Helper()

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	for _, part := range parts {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
			"name":     part.name,
			"filename": part.fileName,
		}))
		if part.contentType != "" {
			header.Set("Content-Type", part.contentType)
		}

		target, err := writer.CreatePart(header)
		if err != nil {
			t.Fatalf("multipart part %q: %v", part.name, err)
		}

		if _, err := target.Write(part.data); err != nil {
			t.Fatalf("multipart part %q: %v", part.name, err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart body: %v", err)
	}

	return a.doRaw(http.MethodPost, attachmentsURL(taskID), writer.FormDataContentType(), &body, nil)
}

// uploadPNG uploads one PNG named `name` and answers the Attachment of the 201.
func uploadPNG(t *testing.T, a *testAPI, taskID int64, name string) apigen.Attachment {
	t.Helper()

	res := upload(t, a, taskID, uploadPart{
		name:        "file",
		fileName:    name,
		contentType: "application/octet-stream",
		data:        pngBytes(t, 2, 2),
	})
	if res.Status != http.StatusCreated {
		t.Fatalf("upload %q: status %d, want %d (body %q)", name, res.Status, http.StatusCreated, res.Body)
	}

	return decodeJSON[apigen.Attachment](t, res)
}

// newAttachmentTask creates one Project and Task to attach images to.
func newAttachmentTask(t *testing.T, a *testAPI) (apigen.Project, apigen.Board, apigen.Task) {
	t.Helper()

	project := newProject(t, a, map[string]any{"name": "Дом"})
	board := getBoard(t, a, project.Id)
	task := newTask(t, a, board, "Починить кран на кухне")

	return project, board, task
}

// archiveTask moves a Task into the Final column and marks it Archived.
func archiveTask(t *testing.T, a *testAPI, taskID int64, board apigen.Board) {
	t.Helper()

	var finalID int64

	for _, column := range board.Columns {
		if column.IsFinal {
			finalID = column.Id

			break
		}
	}

	if finalID == 0 {
		t.Fatal("the Board has no Final column")
	}

	moveTask(t, a, taskID, map[string]any{"columnId": finalID, "placement": "end"})

	if _, err := a.db.ExecContext(t.Context(),
		`UPDATE tasks SET archived_at = ? WHERE id = ?`, testNow.Add(-60*60*1000).UnixMilli(), taskID); err != nil {
		t.Fatalf("archive task %d: %v", taskID, err)
	}
}

// attachmentFile is the path of one Attachment file under the test data dir.
func attachmentFile(a *testAPI, taskID, id int64, ext string) string {
	return filepath.Join(a.dataDir, "attachments", strconv.FormatInt(taskID, 10),
		fmt.Sprintf("%d.%s", id, ext))
}

// countAttachments answers the number of rows of one Task.
func countAttachments(t *testing.T, a *testAPI, taskID int64) int {
	t.Helper()

	var count int

	if err := a.db.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM attachments WHERE task_id = ?`, taskID).Scan(&count); err != nil {
		t.Fatalf("count attachments: %v", err)
	}

	return count
}

// TestAttachmentsSchema is AC-1: the two CHECKs of data-model.md and the
// cascade of a deleted Task.
func TestAttachmentsSchema(t *testing.T) {
	a := newTestAPI(t)
	_, _, task := newAttachmentTask(t, a)

	const insert = `INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
		VALUES (?, ?, ?, ?, 1, 1, 1, 0)`

	if _, err := a.db.ExecContext(t.Context(), insert, task.Id, "a.bmp", "image/bmp", "png"); err == nil {
		t.Error("content_type image/bmp: inserted, want a CHECK failure")
	}

	if _, err := a.db.ExecContext(t.Context(), insert, task.Id, "a.jpeg", "image/png", "jpeg"); err == nil {
		t.Error("ext jpeg: inserted, want a CHECK failure")
	}

	if _, err := a.db.ExecContext(t.Context(), insert, task.Id, "a.png", "image/png", "png"); err != nil {
		t.Fatalf("insert a valid row: %v", err)
	}

	if got := countAttachments(t, a, task.Id); got != 1 {
		t.Fatalf("rows before delete: got %d, want 1", got)
	}

	res := a.do(http.MethodDelete, taskURL(task.Id), nil)
	if res.Status != http.StatusNoContent {
		t.Fatalf("delete task: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	if got := countAttachments(t, a, task.Id); got != 0 {
		t.Errorf("rows after delete: got %d, want 0", got)
	}
}

// TestUploadAttachment is AC-5 and AC-6.
func TestUploadAttachment(t *testing.T) {
	t.Run("png", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)
		before := getTask(t, a, task.Id)

		res := upload(t, a, task.Id, uploadPart{
			name:        "file",
			fileName:    "x.txt",
			contentType: "application/octet-stream",
			data:        pngBytes(t, 3, 2),
		})
		if res.Status != http.StatusCreated {
			t.Fatalf("status: got %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
		}

		attachment := decodeJSON[apigen.Attachment](t, res)

		switch {
		case attachment.ContentType != apigen.AttachmentContentTypeImagepng:
			t.Errorf("contentType: got %q, want image/png", attachment.ContentType)
		case attachment.Url != attachmentURL(attachment.Id):
			t.Errorf("url: got %q, want %q", attachment.Url, attachmentURL(attachment.Id))
		case attachment.FileName != "x.txt":
			t.Errorf("fileName: got %q, want %q", attachment.FileName, "x.txt")
		case attachment.Width != 3 || attachment.Height != 2:
			t.Errorf("dimensions: got %d × %d, want 3 × 2", attachment.Width, attachment.Height)
		case attachment.UsedInDescription:
			t.Error("usedInDescription: got true, want false")
		}

		if _, err := os.Stat(attachmentFile(a, task.Id, attachment.Id, "png")); err != nil {
			t.Errorf("file: %v", err)
		}

		// An upload never changes the Task `version` (api/openapi.yaml Task.version).
		if after := getTask(t, a, task.Id); after.Version != before.Version {
			t.Errorf("version: got %d, want %d", after.Version, before.Version)
		}
	})

	t.Run("unsupported", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		res := upload(t, a, task.Id, uploadPart{name: "file", fileName: "a.png", contentType: "image/png", data: []byte("это не картинка")})
		wantProblem(t, res, http.StatusUnsupportedMediaType, apigen.ErrorCodeUnsupportedMediaType)
	})

	t.Run("too_large", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		data := append(pngHeader(t, 1, 1), make([]byte, 10<<20+1)...)

		res := upload(t, a, task.Id, uploadPart{name: "file", fileName: "a.png", contentType: "image/png", data: data})
		wantProblem(t, res, http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge)
	})

	t.Run("content_length_limit", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		data := make([]byte, (10<<20)+(64<<10)+1)

		res := upload(t, a, task.Id, uploadPart{name: "file", fileName: "a.png", contentType: "image/png", data: data})
		wantProblem(t, res, http.StatusRequestEntityTooLarge, apigen.ErrorCodePayloadTooLarge)
	})

	t.Run("image_too_large", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		res := upload(t, a, task.Id, uploadPart{
			name: "file", fileName: "wide.png", contentType: "image/png",
			data: pngHeader(t, 20001, 1),
		})
		wantProblem(t, res, http.StatusUnprocessableEntity, apigen.ErrorCodeImageTooLarge)
	})

	t.Run("missing_file", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		res := upload(t, a, task.Id, uploadPart{name: "other", fileName: "a.png", contentType: "image/png", data: pngBytes(t, 1, 1)})
		problem := wantProblem(t, res, http.StatusBadRequest, apigen.ErrorCodeValidationFailed)

		if problem.Errors == nil || (*problem.Errors)["file"] != apigen.FieldCodeRequired {
			t.Errorf("errors: got %v, want file = required", problem.Errors)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		a := newTestAPI(t)

		res := upload(t, a, 999, uploadPart{name: "file", fileName: "a.png", contentType: "image/png", data: pngBytes(t, 1, 1)})
		wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)
	})

	t.Run("archived", func(t *testing.T) {
		a := newTestAPI(t)
		_, board, task := newAttachmentTask(t, a)
		archiveTask(t, a, task.Id, board)

		res := upload(t, a, task.Id, uploadPart{name: "file", fileName: "a.png", contentType: "image/png", data: pngBytes(t, 1, 1)})
		wantProblem(t, res, http.StatusConflict, apigen.ErrorCodeTaskArchived)
	})

	t.Run("limit_100", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		for index := range 100 {
			if _, err := a.db.ExecContext(t.Context(),
				`INSERT INTO attachments (task_id, file_name, content_type, ext, size_bytes, width, height, created_at)
				 VALUES (?, ?, 'image/png', 'png', 1, 1, 1, ?)`,
				task.Id, fmt.Sprintf("%d.png", index), index); err != nil {
				t.Fatalf("insert attachment %d: %v", index, err)
			}
		}

		res := upload(t, a, task.Id, uploadPart{name: "file", fileName: "a.png", contentType: "image/png", data: pngBytes(t, 1, 1)})
		wantProblem(t, res, http.StatusConflict, apigen.ErrorCodeTooManyAttachments)
	})

	t.Run("unregistered_part_type", func(t *testing.T) {
		a := newTestAPI(t)
		_, _, task := newAttachmentTask(t, a)

		// The client MIME type is ignored: the bytes decide (P-11).
		ok := upload(t, a, task.Id, uploadPart{
			name: "file", fileName: "a.png", contentType: "image/bmp", data: pngBytes(t, 1, 1),
		})
		if ok.Status != http.StatusCreated {
			t.Fatalf("png in image/bmp: status %d, want %d (body %q)", ok.Status, http.StatusCreated, ok.Body)
		}

		if got := decodeJSON[apigen.Attachment](t, ok).ContentType; got != apigen.AttachmentContentTypeImagepng {
			t.Errorf("contentType: got %q, want image/png", got)
		}

		bad := upload(t, a, task.Id, uploadPart{
			name: "file", fileName: "a.svg", contentType: "image/svg+xml", data: []byte("это не картинка"),
		})
		wantProblem(t, bad, http.StatusUnsupportedMediaType, apigen.ErrorCodeUnsupportedMediaType)
	})
}

// TestListAttachments is AC-7.
func TestListAttachments(t *testing.T) {
	a := newTestAPI(t)
	_, board, task := newAttachmentTask(t, a)

	res := a.do(http.MethodGet, attachmentsURL(task.Id), nil)
	if res.Status != http.StatusOK {
		t.Fatalf("empty list: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	if got := string(res.Body); got != "[]\n" && got != "[]" {
		t.Errorf("empty list body: got %q, want []", got)
	}

	first := uploadPNG(t, a, task.Id, "кран.png")
	second := uploadPNG(t, a, task.Id, "схема.png")

	// The Description shows only the second image.
	before := getTask(t, a, task.Id)

	markdown := fmt.Sprintf("До\n![схема.png](%s)\nПосле", second.Url)
	updatedTask(t, a, task.Id, map[string]any{"description": markdown, "version": before.Version})

	res = a.do(http.MethodGet, attachmentsURL(task.Id), nil)
	if res.Status != http.StatusOK {
		t.Fatalf("list: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	items := decodeJSON[[]apigen.Attachment](t, res)
	if len(items) != 2 {
		t.Fatalf("list: got %d items, want 2", len(items))
	}

	if items[0].Id != first.Id || items[1].Id != second.Id {
		t.Errorf("order: got %d, %d, want %d, %d", items[0].Id, items[1].Id, first.Id, second.Id)
	}

	if items[0].UsedInDescription || !items[1].UsedInDescription {
		t.Errorf("usedInDescription: got %v, %v, want false, true",
			items[0].UsedInDescription, items[1].UsedInDescription)
	}

	// An Archived Task still lists its Attachments (P-11, P-13).
	archiveTask(t, a, task.Id, board)

	res = a.do(http.MethodGet, attachmentsURL(task.Id), nil)
	if res.Status != http.StatusOK {
		t.Fatalf("archived list: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	res = a.do(http.MethodGet, attachmentsURL(999), nil)
	wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)
}

// TestGetAttachmentFile is AC-8.
func TestGetAttachmentFile(t *testing.T) {
	a := newTestAPI(t)
	_, _, task := newAttachmentTask(t, a)

	data := pngBytes(t, 4, 3)
	res := upload(t, a, task.Id, uploadPart{
		name: "file", fileName: "кран.png", contentType: "image/png", data: data,
	})
	if res.Status != http.StatusCreated {
		t.Fatalf("upload: status %d, want %d (body %q)", res.Status, http.StatusCreated, res.Body)
	}

	attachment := decodeJSON[apigen.Attachment](t, res)

	res = a.do(http.MethodGet, attachmentURL(attachment.Id), nil)
	if res.Status != http.StatusOK {
		t.Fatalf("file: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	if !bytes.Equal(res.Body, data) {
		t.Errorf("file: got %d bytes, want %d", len(res.Body), len(data))
	}

	wants := map[string]string{
		"Content-Type":           "image/png",
		"Cache-Control":          "private, max-age=31536000, immutable",
		"Content-Disposition":    "inline; filename*=UTF-8''%D0%BA%D1%80%D0%B0%D0%BD.png",
		"X-Content-Type-Options": "nosniff",
	}

	for header, want := range wants {
		if got := res.Header.Get(header); got != want {
			t.Errorf("%s: got %q, want %q", header, got, want)
		}
	}

	if got, want := res.Header.Get("Content-Length"), strconv.Itoa(len(data)); got != want {
		t.Errorf("Content-Length: got %q, want %q", got, want)
	}

	// A row whose file is gone is a logged 404.
	if err := os.Remove(attachmentFile(a, task.Id, attachment.Id, "png")); err != nil {
		t.Fatalf("remove file: %v", err)
	}

	res = a.do(http.MethodGet, attachmentURL(attachment.Id), nil)
	wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)

	res = a.do(http.MethodGet, attachmentURL(999), nil)
	wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)
}

// TestDeleteAttachment is AC-9.
func TestDeleteAttachment(t *testing.T) {
	a := newTestAPI(t)
	_, board, task := newAttachmentTask(t, a)

	used := uploadPNG(t, a, task.Id, "кран.png")
	unused := uploadPNG(t, a, task.Id, "схема.png")

	// The Description shows the used image and one Checklist item.
	before := getTask(t, a, task.Id)

	markdown := fmt.Sprintf("Капает кран.\n\n- [x] Купить картридж\n![кран.png](%s)", used.Url)
	patched := updatedTask(t, a, task.Id, map[string]any{"description": markdown, "version": before.Version})

	res := a.do(http.MethodDelete, attachmentURL(used.Id), nil)
	if res.Status != http.StatusOK {
		t.Fatalf("delete used: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	deleted := decodeJSON[apigen.Task](t, res)

	if strings.Contains(deleted.Description, used.Url) {
		t.Errorf("description: %q still holds the image", deleted.Description)
	}

	if deleted.Version != patched.Version+1 {
		t.Errorf("version: got %d, want %d", deleted.Version, patched.Version+1)
	}

	stored := readAttachmentTaskText(t, a, task.Id)

	switch {
	case stored.description != deleted.Description:
		t.Errorf("stored description: got %q, want %q", stored.description, deleted.Description)
	case strings.Contains(stored.searchText, "кран.png"):
		t.Errorf("search_text: %q still holds the image", stored.searchText)
	case stored.checklistTotal != 1 || stored.checklistDone != 1:
		t.Errorf("checklist: got %d/%d, want 1/1", stored.checklistTotal, stored.checklistDone)
	}

	if _, err := os.Stat(attachmentFile(a, task.Id, used.Id, "png")); !os.IsNotExist(err) {
		t.Errorf("file of the deleted Attachment: got %v, want a missing file", err)
	}

	// An unused Attachment bumps the version and keeps the Description.
	version := deleted.Version

	res = a.do(http.MethodDelete, attachmentURL(unused.Id), nil)
	if res.Status != http.StatusOK {
		t.Fatalf("delete unused: status %d, want 200 (body %q)", res.Status, res.Body)
	}

	again := decodeJSON[apigen.Task](t, res)
	if again.Version != version+1 {
		t.Errorf("version after unused delete: got %d, want %d", again.Version, version+1)
	}

	if again.Description != deleted.Description {
		t.Errorf("description after unused delete: got %q, want %q", again.Description, deleted.Description)
	}

	// An Archived Task is read-only.
	third := uploadPNG(t, a, task.Id, "третье.png")
	archiveTask(t, a, task.Id, board)

	res = a.do(http.MethodDelete, attachmentURL(third.Id), nil)
	wantProblem(t, res, http.StatusConflict, apigen.ErrorCodeTaskArchived)

	res = a.do(http.MethodDelete, attachmentURL(999), nil)
	wantProblem(t, res, http.StatusNotFound, apigen.ErrorCodeNotFound)
}

// TestAttachmentCountsAndCleanup is AC-10 and the API half of AC-15.
func TestAttachmentCountsAndCleanup(t *testing.T) {
	a := newTestAPI(t)
	project, _, task := newAttachmentTask(t, a)

	uploadPNG(t, a, task.Id, "кран.png")
	uploadPNG(t, a, task.Id, "схема.png")

	if got := getTask(t, a, task.Id).AttachmentCount; got != 2 {
		t.Errorf("task attachmentCount: got %d, want 2", got)
	}

	cards := getBoard(t, a, project.Id).Cards
	var found bool

	for _, card := range cards {
		if card.Id == task.Id {
			found = true

			if card.AttachmentCount != 2 {
				t.Errorf("card attachmentCount: got %d, want 2", card.AttachmentCount)
			}
		}
	}

	if !found {
		t.Fatalf("the Board has no Card %d", task.Id)
	}

	dir := filepath.Join(a.dataDir, "attachments", strconv.FormatInt(task.Id, 10))

	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("attachments dir: %v", err)
	}

	res := a.do(http.MethodDelete, taskURL(task.Id), nil)
	if res.Status != http.StatusNoContent {
		t.Fatalf("delete task: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("attachments dir after deleteTask: got %v, want a missing dir", err)
	}

	// A deleted Project takes the directories of its Tasks with it.
	other := newProject(t, a, map[string]any{"name": "Работа"})
	otherBoard := getBoard(t, a, other.Id)
	otherTask := newTask(t, a, otherBoard, "Сделать отчёт")
	uploadPNG(t, a, otherTask.Id, "отчёт.png")

	otherDir := filepath.Join(a.dataDir, "attachments", strconv.FormatInt(otherTask.Id, 10))
	if _, err := os.Stat(otherDir); err != nil {
		t.Fatalf("second attachments dir: %v", err)
	}

	res = a.do(http.MethodDelete, projectURL(other.Id), nil)
	if res.Status != http.StatusNoContent {
		t.Fatalf("delete project: status %d, want %d (body %q)", res.Status, http.StatusNoContent, res.Body)
	}

	if _, err := os.Stat(otherDir); !os.IsNotExist(err) {
		t.Errorf("attachments dir after deleteProject: got %v, want a missing dir", err)
	}
}

// attachmentTaskText is the part of a tasks row a delete of an Attachment
// rewrites (A-12).
type attachmentTaskText struct {
	description    string
	searchText     string
	checklistTotal int64
	checklistDone  int64
}

// readAttachmentTaskText reads the Description and its derived fields back.
func readAttachmentTaskText(t *testing.T, a *testAPI, taskID int64) attachmentTaskText {
	t.Helper()

	var row attachmentTaskText

	err := a.db.QueryRowContext(t.Context(),
		`SELECT description, search_text, checklist_total, checklist_done FROM tasks WHERE id = ?`, taskID).
		Scan(&row.description, &row.searchText, &row.checklistTotal, &row.checklistDone)
	if err != nil {
		t.Fatalf("read task %d: %v", taskID, err)
	}

	return row
}

// wantProblem decodes res as a Problem of the wanted status and code.
func wantProblem(t *testing.T, res apiResponse, status int, code apigen.ErrorCode) apigen.Problem {
	t.Helper()

	if res.Status != status {
		t.Fatalf("status: got %d, want %d (body %q)", res.Status, status, res.Body)
	}

	problem := readProblem(t, res)
	if problem.Code != code {
		t.Errorf("code: got %q, want %q", problem.Code, code)
	}

	return problem
}
