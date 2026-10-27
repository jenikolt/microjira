// store_test.go proves the A-12 storage of 017: Stage sniffs and checks an
// upload and leaves no file behind on an error (AC-3), SanitizeFileName keeps a
// display name safe (AC-4) and Sweep removes only what has no row (AC-4).
package attachments

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"microjira/internal/clock"
)

// testNow is the fixed moment of the storage tests.
var testNow = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

// webpOnePixel is a valid 1 × 1 WebP image (P-11 lists WebP, and the stdlib has
// no encoder for it).
const webpOnePixel = "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="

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

// jpegBytes encodes one JPEG image of the given size.
func jpegBytes(t *testing.T, width, height int) []byte {
	t.Helper()

	var buffer bytes.Buffer

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 0x69, G: 0xdb, B: 0x7c, A: 0xff})

	if err := jpeg.Encode(&buffer, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}

	return buffer.Bytes()
}

// gifBytes encodes one GIF image of the given size.
func gifBytes(t *testing.T, width, height int) []byte {
	t.Helper()

	var buffer bytes.Buffer

	img := image.NewPaletted(image.Rect(0, 0, width, height), palette.Plan9)

	if err := gif.Encode(&buffer, img, nil); err != nil {
		t.Fatalf("encode gif: %v", err)
	}

	return buffer.Bytes()
}

// webpBytes decodes the one valid WebP fixture.
func webpBytes(t *testing.T) []byte {
	t.Helper()

	data, err := base64.StdEncoding.DecodeString(webpOnePixel)
	if err != nil {
		t.Fatalf("decode webp fixture: %v", err)
	}

	return data
}

// pngHeader builds a PNG signature and IHDR chunk with a valid CRC and no pixel
// data: DecodeConfig reads it, and a 8000 × 7000 image needs no 224 MB buffer.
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

// newStore opens a data-directory root over a temp dir and closes it before the
// temp dir goes (Windows cannot delete an open handle).
func newStore(t *testing.T) (*Store, *os.Root) {
	t.Helper()

	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatalf("open root: %v", err)
	}

	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close root: %v", err)
		}
	})

	logger := slog.New(slog.DiscardHandler)

	return New(root, clock.NewFake(testNow), logger), root
}

// TestStage is AC-3.
func TestStage(t *testing.T) {
	t.Run("png", func(t *testing.T) {
		store, _ := newStore(t)

		staged, err := store.Stage(bytes.NewReader(pngBytes(t, 3, 2)))
		if err != nil {
			t.Fatalf("stage png: %v", err)
		}

		wantStaged(t, staged, "image/png", "png", 3, 2)
	})

	t.Run("jpeg", func(t *testing.T) {
		store, _ := newStore(t)

		staged, err := store.Stage(bytes.NewReader(jpegBytes(t, 4, 2)))
		if err != nil {
			t.Fatalf("stage jpeg: %v", err)
		}

		wantStaged(t, staged, "image/jpeg", "jpg", 4, 2)
	})

	t.Run("gif", func(t *testing.T) {
		store, _ := newStore(t)

		staged, err := store.Stage(bytes.NewReader(gifBytes(t, 5, 2)))
		if err != nil {
			t.Fatalf("stage gif: %v", err)
		}

		wantStaged(t, staged, "image/gif", "gif", 5, 2)
	})

	t.Run("webp", func(t *testing.T) {
		store, _ := newStore(t)

		staged, err := store.Stage(bytes.NewReader(webpBytes(t)))
		if err != nil {
			t.Fatalf("stage webp: %v", err)
		}

		wantStaged(t, staged, "image/webp", "webp", 1, 1)
	})

	t.Run("unsupported", func(t *testing.T) {
		store, root := newStore(t)

		_, err := store.Stage(strings.NewReader("это не картинка"))
		if !errors.Is(err, ErrUnsupported) {
			t.Fatalf("stage text: got %v, want %v", err, ErrUnsupported)
		}

		wantEmptyTmp(t, root)
	})

	t.Run("too_large", func(t *testing.T) {
		store, root := newStore(t)

		data := append(pngHeader(t, 1, 1), make([]byte, MaxFileBytes+1)...)

		_, err := store.Stage(bytes.NewReader(data))
		if !errors.Is(err, ErrTooLarge) {
			t.Fatalf("stage %d bytes: got %v, want %v", len(data), err, ErrTooLarge)
		}

		wantEmptyTmp(t, root)
	})

	t.Run("body_limit", func(t *testing.T) {
		store, root := newStore(t)

		body := http.MaxBytesReader(httptest.NewRecorder(), io.NopCloser(bytes.NewReader(pngBytes(t, 2, 2))), 8)

		_, err := store.Stage(body)
		if !errors.Is(err, ErrTooLarge) {
			t.Fatalf("stage a body over the limit: got %v, want %v", err, ErrTooLarge)
		}

		wantEmptyTmp(t, root)
	})

	t.Run("image_too_wide", func(t *testing.T) {
		store, root := newStore(t)

		_, err := store.Stage(bytes.NewReader(pngHeader(t, MaxSide+1, 1)))
		if !errors.Is(err, ErrImageTooLarge) {
			t.Fatalf("stage %d px wide: got %v, want %v", MaxSide+1, err, ErrImageTooLarge)
		}

		wantEmptyTmp(t, root)
	})

	t.Run("image_too_many_pixels", func(t *testing.T) {
		store, root := newStore(t)

		_, err := store.Stage(bytes.NewReader(pngHeader(t, 8000, 7000)))
		if !errors.Is(err, ErrImageTooLarge) {
			t.Fatalf("stage 8000 × 7000: got %v, want %v", err, ErrImageTooLarge)
		}

		wantEmptyTmp(t, root)
	})

	t.Run("commit", func(t *testing.T) {
		store, root := newStore(t)

		staged, err := store.Stage(bytes.NewReader(pngBytes(t, 2, 2)))
		if err != nil {
			t.Fatalf("stage png: %v", err)
		}

		if err := store.Commit(staged, 7, 42); err != nil {
			t.Fatalf("commit: %v", err)
		}

		if _, err := root.Stat("attachments/7/42.png"); err != nil {
			t.Fatalf("committed file: %v", err)
		}

		wantEmptyTmp(t, root)
	})
}

// wantStaged proves the fields Stage answered.
func wantStaged(t *testing.T, staged *Staged, contentType, ext string, width, height int) {
	t.Helper()

	switch {
	case staged.ContentType != contentType:
		t.Errorf("content type: got %q, want %q", staged.ContentType, contentType)
	case staged.Ext != ext:
		t.Errorf("ext: got %q, want %q", staged.Ext, ext)
	case staged.Width != width || staged.Height != height:
		t.Errorf("dimensions: got %d × %d, want %d × %d", staged.Width, staged.Height, width, height)
	case staged.Size <= 0:
		t.Errorf("size: got %d, want > 0", staged.Size)
	}
}

// wantEmptyTmp proves a failed Stage left nothing in tmp/.
func wantEmptyTmp(t *testing.T, root *os.Root) {
	t.Helper()

	entries, err := fs.ReadDir(root.FS(), tmpDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return
		}

		t.Fatalf("read tmp: %v", err)
	}

	if len(entries) != 0 {
		t.Fatalf("tmp is not empty: %d file(s)", len(entries))
	}
}

// TestSanitizeFileName is AC-4.
func TestSanitizeFileName(t *testing.T) {
	tests := []struct {
		name string
		file string
		ext  string
		want string
	}{
		{name: "plain", file: "кран.png", ext: "png", want: "кран.png"},
		{name: "unix_path", file: "../../etc/макет.png", ext: "png", want: "макет.png"},
		{name: "windows_path", file: `C:\temp\схема.png`, ext: "png", want: "схема.png"},
		{name: "both_separators", file: `a/b\c.png`, ext: "png", want: "c.png"},
		{name: "control_characters", file: "a\x00b\x1fc\x7f\u0085.png", ext: "png", want: "abc.png"},
		{name: "line_separators", file: "a\u2028b\u2029.png", ext: "png", want: "ab.png"},
		{name: "trimmed", file: "  файл.png \t", ext: "png", want: "файл.png"},
		{name: "empty", file: "", ext: "jpg", want: "image.jpg"},
		{name: "spaces_only", file: "   ", ext: "gif", want: "image.gif"},
		{name: "path_only", file: `C:\`, ext: "webp", want: "image.webp"},
		{name: "long", file: strings.Repeat("я", 300) + ".png", ext: "png", want: strings.Repeat("я", 200)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SanitizeFileName(test.file, test.ext); got != test.want {
				t.Errorf("SanitizeFileName(%q, %q): got %q, want %q", test.file, test.ext, got, test.want)
			}
		})
	}
}

// TestSweep is AC-4.
func TestSweep(t *testing.T) {
	var logs bytes.Buffer

	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatalf("open root: %v", err)
	}

	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close root: %v", err)
		}
	})

	store := New(root, clock.NewFake(testNow), slog.New(slog.NewTextHandler(&logs, nil)))

	old := testNow.Add(-2 * time.Hour)
	fresh := testNow.Add(-time.Minute)

	writeFile(t, root, "attachments/7/1.png", old)
	writeFile(t, root, "attachments/7/2.png", old)
	writeFile(t, root, "attachments/7/3.png", fresh)
	writeFile(t, root, "attachments/8/4.png", old)
	writeFile(t, root, "tmp/upload-old.part", old)
	writeFile(t, root, "tmp/upload-new.part", fresh)
	writeFile(t, root, "tmp/notes.txt", old)

	known := map[string]bool{
		"7/1.png": true,
		"9/5.png": true,
	}

	store.Sweep(known)

	wants := []struct {
		name   string
		exists bool
	}{
		{name: "attachments/7/1.png", exists: true},
		{name: "attachments/7/2.png", exists: false},
		{name: "attachments/7/3.png", exists: true},
		{name: "attachments/8", exists: false},
		{name: "tmp/upload-old.part", exists: false},
		{name: "tmp/upload-new.part", exists: true},
		{name: "tmp/notes.txt", exists: true},
	}

	for _, want := range wants {
		_, err := root.Stat(want.name)
		switch {
		case want.exists && err != nil:
			t.Errorf("%s: gone, want kept (%v)", want.name, err)
		case !want.exists && !errors.Is(err, fs.ErrNotExist):
			t.Errorf("%s: kept, want removed (%v)", want.name, err)
		}
	}

	message := logs.String()
	if !strings.Contains(message, "attachment row has no file") {
		t.Errorf("log: got %q, want a missing-file warning", message)
	}
	if !strings.Contains(message, "id=5") {
		t.Errorf("log: got %q, want the id of the missing file", message)
	}
}

// writeFile writes one file through the root and sets its modification time.
func writeFile(t *testing.T, root *os.Root, name string, modTime time.Time) {
	t.Helper()

	if err := root.MkdirAll(pathDir(name), 0o700); err != nil {
		t.Fatalf("mkdir %s: %v", name, err)
	}

	if err := root.WriteFile(name, []byte("data"), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}

	if err := root.Chtimes(name, modTime, modTime); err != nil {
		t.Fatalf("chtimes %s: %v", name, err)
	}
}

// pathDir is the directory part of a slash-separated path.
func pathDir(name string) string {
	if index := strings.LastIndexByte(name, '/'); index > 0 {
		return name[:index]
	}

	return "."
}

// TestCopyFile is the CopyFile half of AC-4 of task 057: the bytes of
// attachments/3/5.png land in attachments/8/9.png (A-12, P-27), the source
// stays, and an existing target is never overwritten.
func TestCopyFile(t *testing.T) {
	store, root := newStore(t)

	want := pngBytes(t, 2, 2)

	if err := root.MkdirAll("attachments/3", 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	if err := root.WriteFile("attachments/3/5.png", want, 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}

	if err := store.CopyFile(3, 5, 8, 9, "png"); err != nil {
		t.Fatalf("CopyFile: %v", err)
	}

	for _, name := range []string{"attachments/8/9.png", "attachments/3/5.png"} {
		got, err := root.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}

		if !bytes.Equal(got, want) {
			t.Errorf("%s: got %d bytes, want the %d bytes of the source", name, len(got), len(want))
		}
	}

	if err := store.CopyFile(3, 5, 8, 9, "png"); err == nil {
		t.Error("CopyFile onto an existing file: got nil, want an error")
	}

	if err := store.CopyFile(3, 6, 8, 10, "png"); err == nil {
		t.Error("CopyFile of a missing file: got nil, want an error")
	}

	if _, err := root.Stat("attachments/8/10.png"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("target of a failed copy: stat got %v, want not exist", err)
	}
}
