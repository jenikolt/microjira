// tz_test.go proves AC-1 and AC-2: the DST rules of a Deadline moment, the
// Owner time zone of an Instance, the local "today" and the ISO weeks of the
// Timesheet (A-9, P-7, P-9).
package tz

import (
	"testing"
	"time"
)

func TestLoadOwnerLocation(t *testing.T) {
	t.Run("empty_is_utc", func(t *testing.T) {
		location, err := LoadOwnerLocation("")
		if err != nil {
			t.Fatalf("LoadOwnerLocation(\"\"): %v", err)
		}

		if location != time.UTC {
			t.Errorf("location: got %v, want time.UTC", location)
		}
	})

	t.Run("iana_name", func(t *testing.T) {
		location, err := LoadOwnerLocation("Europe/Moscow")
		if err != nil {
			t.Fatalf("LoadOwnerLocation(Europe/Moscow): %v", err)
		}

		if got, want := location.String(), "Europe/Moscow"; got != want {
			t.Errorf("location: got %q, want %q", got, want)
		}
	})

	for _, name := range []string{"Local", "Mars/Olympus"} {
		t.Run("rejects_"+name, func(t *testing.T) {
			if _, err := LoadOwnerLocation(name); err == nil {
				t.Fatalf("LoadOwnerLocation(%q): got no error, want one", name)
			}
		})
	}
}

func TestLocalToday(t *testing.T) {
	moscow, err := LoadOwnerLocation("Europe/Moscow")
	if err != nil {
		t.Fatalf("LoadOwnerLocation: %v", err)
	}

	// 21:30 UTC on 14 October is already the next local day in Moscow (UTC+3).
	now := time.Date(2026, 10, 14, 21, 30, 0, 0, time.UTC)

	if got, want := LocalToday(moscow, now), "2026-10-15"; got != want {
		t.Errorf("LocalToday: got %q, want %q", got, want)
	}

	if got, want := LocalToday(time.UTC, now), "2026-10-14"; got != want {
		t.Errorf("LocalToday(UTC): got %q, want %q", got, want)
	}
}

// TestDeadlineAt is AC-1: the wall clock of a Deadline in the Owner time zone,
// including both DST transitions of Europe/Berlin in 2026 (29 March and
// 25 October, at 01:00 UTC).
func TestDeadlineAt(t *testing.T) {
	berlin, err := LoadOwnerLocation("Europe/Berlin")
	if err != nil {
		t.Fatalf("LoadOwnerLocation(Europe/Berlin): %v", err)
	}

	moscow, err := LoadOwnerLocation("Europe/Moscow")
	if err != nil {
		t.Fatalf("LoadOwnerLocation(Europe/Moscow): %v", err)
	}

	cases := []struct {
		name      string
		date      string
		timeOfDay string
		location  *time.Location
		want      string
		wantErr   bool
	}{
		{
			name: "berlin_dst_gap", date: "2026-03-29", timeOfDay: "02:30", location: berlin,
			want: "2026-03-29T01:30:00Z",
		},
		{
			name: "berlin_dst_overlap_earlier", date: "2026-10-25", timeOfDay: "02:30", location: berlin,
			want: "2026-10-25T00:30:00Z",
		},
		{
			name: "berlin_dst_overlap_start", date: "2026-10-25", timeOfDay: "02:00", location: berlin,
			want: "2026-10-25T00:00:00Z",
		},
		{
			name: "berlin_after_overlap", date: "2026-10-25", timeOfDay: "03:00", location: berlin,
			want: "2026-10-25T02:00:00Z",
		},
		{
			name: "berlin_date_only_eve_of_dst", date: "2026-03-28", location: berlin,
			want: "2026-03-28T23:00:00Z",
		},
		{
			name: "moscow_timed", date: "2026-10-14", timeOfDay: "18:00", location: moscow,
			want: "2026-10-14T15:00:00Z",
		},
		{
			name: "moscow_date_only", date: "2026-10-14", location: moscow,
			want: "2026-10-14T21:00:00Z",
		},
		{
			name: "bad_date", date: "2026-02-30", timeOfDay: "10:00", location: moscow,
			wantErr: true,
		},
		{
			name: "bad_hour_range", date: "2026-10-14", timeOfDay: "24:00", location: moscow,
			wantErr: true,
		},
		{
			name: "one_digit_hour", date: "2026-10-14", timeOfDay: "9:00", location: moscow,
			wantErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := DeadlineAt(testCase.date, testCase.timeOfDay, testCase.location)

			if testCase.wantErr {
				if err == nil {
					t.Fatalf("DeadlineAt(%q, %q): got %v, want an error", testCase.date, testCase.timeOfDay, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("DeadlineAt(%q, %q): %v", testCase.date, testCase.timeOfDay, err)
			}

			want, err := time.Parse(time.RFC3339, testCase.want)
			if err != nil {
				t.Fatalf("parse %q: %v", testCase.want, err)
			}

			if !got.Equal(want) {
				t.Errorf("DeadlineAt(%q, %q): got %s, want %s",
					testCase.date, testCase.timeOfDay, got.UTC().Format(time.RFC3339), testCase.want)
			}
		})
	}
}

// TestWeekDates is AC-2: the Monday … Sunday of an ISO week, and the week
// numbers a year does not have.
func TestWeekDates(t *testing.T) {
	cases := []struct {
		week    string
		want    [7]string
		wantErr bool
	}{
		{
			week: "2026-W42",
			want: [7]string{
				"2026-10-12", "2026-10-13", "2026-10-14", "2026-10-15",
				"2026-10-16", "2026-10-17", "2026-10-18",
			},
		},
		{
			week: "2026-W01",
			want: [7]string{
				"2025-12-29", "2025-12-30", "2025-12-31", "2026-01-01",
				"2026-01-02", "2026-01-03", "2026-01-04",
			},
		},
		{
			week: "2026-W53",
			want: [7]string{
				"2026-12-28", "2026-12-29", "2026-12-30", "2026-12-31",
				"2027-01-01", "2027-01-02", "2027-01-03",
			},
		},
		{week: "2025-W53", wantErr: true},
		{week: "2026-W00", wantErr: true},
		{week: "2026-W54", wantErr: true},
		{week: "2026-42", wantErr: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.week, func(t *testing.T) {
			got, err := WeekDates(testCase.week)

			if testCase.wantErr {
				if err == nil {
					t.Fatalf("WeekDates(%q): got %v, want an error", testCase.week, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("WeekDates(%q): %v", testCase.week, err)
			}

			if got != testCase.want {
				t.Errorf("WeekDates(%q):\n got %v\nwant %v", testCase.week, got, testCase.want)
			}
		})
	}
}

// TestIsoWeek is AC-2: the ISO week of a local date, including the two dates
// where the ISO year differs from the calendar one.
func TestIsoWeek(t *testing.T) {
	cases := []struct {
		date    string
		want    string
		wantErr bool
	}{
		{date: "2027-01-03", want: "2026-W53"},
		{date: "2025-12-29", want: "2026-W01"},
		{date: "2026-10-14", want: "2026-W42"},
		{date: "2026-13-01", wantErr: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.date, func(t *testing.T) {
			got, err := IsoWeek(testCase.date)

			if testCase.wantErr {
				if err == nil {
					t.Fatalf("IsoWeek(%q): got %q, want an error", testCase.date, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("IsoWeek(%q): %v", testCase.date, err)
			}

			if got != testCase.want {
				t.Errorf("IsoWeek(%q): got %q, want %q", testCase.date, got, testCase.want)
			}
		})
	}
}
