// placement_test.go proves the one placement rule the moves share (A-7): the
// three placements, the anchor at either end and the two anchor failures.
package httpapi

import (
	"errors"
	"slices"
	"testing"

	"microjira/internal/apigen"
)

// TestPlaceID is AC-8: `start`, `end`, `after` the first and the last item, a
// missing anchor and an unknown anchor.
func TestPlaceID(t *testing.T) {
	after := func(id int64) *int64 {
		return &id
	}

	tests := []struct {
		name      string
		placement apigen.Placement
		afterID   *int64
		want      []int64
		wantErr   error
	}{
		{name: "start", placement: apigen.PlacementStart, want: []int64{9, 1, 2, 3}},
		{name: "end", placement: apigen.PlacementEnd, want: []int64{1, 2, 3, 9}},
		{
			name:      "after_first",
			placement: apigen.PlacementAfter,
			afterID:   after(1),
			want:      []int64{1, 9, 2, 3},
		},
		{
			name:      "after_last",
			placement: apigen.PlacementAfter,
			afterID:   after(3),
			want:      []int64{1, 2, 3, 9},
		},
		{
			name:      "after_middle",
			placement: apigen.PlacementAfter,
			afterID:   after(2),
			want:      []int64{1, 2, 9, 3},
		},
		{
			name:      "missing_anchor",
			placement: apigen.PlacementAfter,
			wantErr:   errAnchorRequired,
		},
		{
			name:      "unknown_anchor",
			placement: apigen.PlacementAfter,
			afterID:   after(99),
			wantErr:   errAnchorNotFound,
		},
		{
			name:      "own_id_is_no_anchor",
			placement: apigen.PlacementAfter,
			afterID:   after(9),
			wantErr:   errAnchorNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scope := []int64{1, 2, 3}

			got, err := placeID(scope, 9, tt.placement, tt.afterID)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error: got %v, want %v", err, tt.wantErr)
				}
				if got != nil {
					t.Errorf("order: got %v, want nil", got)
				}
			} else if err != nil {
				t.Fatalf("placeID: %v", err)
			} else if !slices.Equal(got, tt.want) {
				t.Errorf("order: got %v, want %v", got, tt.want)
			}

			// The scope of the caller is never touched (P-5).
			if want := []int64{1, 2, 3}; !slices.Equal(scope, want) {
				t.Errorf("scope: got %v, want %v", scope, want)
			}
		})
	}

	t.Run("empty_scope", func(t *testing.T) {
		got, err := placeID(nil, 9, apigen.PlacementEnd, nil)
		if err != nil {
			t.Fatalf("placeID: %v", err)
		}

		if want := []int64{9}; !slices.Equal(got, want) {
			t.Errorf("order: got %v, want %v", got, want)
		}
	})
}
