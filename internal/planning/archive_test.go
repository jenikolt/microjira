// archive_test.go proves AC-6 of task 051: the auto-archive cutoff of P-13
// (phase A) is 00:00 of the local date N days before today, also across a DST
// transition (A-9).
package planning

import (
	"testing"
	"time"
)

// TestAutoArchiveCutoff is AC-6.
func TestAutoArchiveCutoff(t *testing.T) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatalf("load Europe/Moscow: %v", err)
	}

	// Berlin moves its clocks forward on 2026-03-29 at 02:00 CET.
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatalf("load Europe/Berlin: %v", err)
	}

	cases := []struct {
		name  string
		today string
		days  int
		loc   *time.Location
		want  time.Time
	}{
		{"moscow_example", "2026-10-16", 7, moscow, time.Date(2026, 10, 8, 21, 0, 0, 0, time.UTC)},
		{"berlin_cet_day", "2026-04-05", 7, berlin, time.Date(2026, 3, 28, 23, 0, 0, 0, time.UTC)},
		{"berlin_cest_day", "2026-04-06", 7, berlin, time.Date(2026, 3, 29, 22, 0, 0, 0, time.UTC)},
		{"utc_three_days", "2026-01-02", 3, time.UTC, time.Date(2025, 12, 30, 0, 0, 0, 0, time.UTC)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AutoArchiveCutoff(tc.today, tc.days, tc.loc)
			if err != nil {
				t.Fatalf("AutoArchiveCutoff: %v", err)
			}

			if got != tc.want.UnixMilli() {
				t.Errorf("got %d (%s), want %d (%s)", got, time.UnixMilli(got).UTC().Format(time.RFC3339),
					tc.want.UnixMilli(), tc.want.Format(time.RFC3339))
			}
		})
	}

	// The example of the task in Unix ms, as AC-6 writes it.
	if got, _ := AutoArchiveCutoff("2026-10-16", 7, moscow); got != 1791493200000 {
		t.Errorf("moscow example: got %d, want 1791493200000", got)
	}

	for _, bad := range []struct {
		today string
		days  int
	}{{"2026-13-01", 7}, {"16.10.2026", 7}, {"2026-10-16", -1}} {
		if _, err := AutoArchiveCutoff(bad.today, bad.days, moscow); err == nil {
			t.Errorf("AutoArchiveCutoff(%q, %d): got no error", bad.today, bad.days)
		}
	}
}
