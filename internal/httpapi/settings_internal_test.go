// settings_internal_test.go proves the A-9 read path the four task screens use:
// ownerLocation answers UTC until the first login stores the Owner time zone,
// and the stored zone after that.
package httpapi

import (
	"log/slog"
	"testing"
	"time"

	"microjira/internal/clock"
	"microjira/internal/db"
)

func TestOwnerLocation(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC))

	handle, err := db.OpenDataDir(t.Context(), t.TempDir(), clk, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("OpenDataDir: %v", err)
	}

	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close data dir: %v", err)
		}
	})

	server := New(Deps{DB: handle.DB, Clock: clk})

	location, err := server.ownerLocation(t.Context())
	if err != nil {
		t.Fatalf("ownerLocation of a fresh Instance: %v", err)
	}

	if location != time.UTC {
		t.Errorf("fresh Instance: got %v, want time.UTC", location)
	}

	if _, err := handle.DB.ExecContext(t.Context(),
		"UPDATE settings SET time_zone = ? WHERE id = 1", "Europe/Moscow"); err != nil {
		t.Fatalf("store the time zone: %v", err)
	}

	location, err = server.ownerLocation(t.Context())
	if err != nil {
		t.Fatalf("ownerLocation with a stored zone: %v", err)
	}

	if got, want := location.String(), "Europe/Moscow"; got != want {
		t.Errorf("stored zone: got %q, want %q", got, want)
	}
}
