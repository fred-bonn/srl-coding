package srs

import (
	"testing"
	"time"
)

func TestFixedNextDue(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour

	tests := []struct {
		name    string
		correct []bool
		want    time.Duration
	}{
		{"no reviews yet", nil, 0},
		{"lesson phase failure", []bool{false}, day},
		{"lesson completed", []bool{true}, day},
		{"two passes", []bool{true, true}, 3 * day},
		{"three passes", []bool{true, true, true}, 7 * day},
		{"four passes", []bool{true, true, true, true}, 14 * day},
		{"five passes", []bool{true, true, true, true, true}, 30 * day},
		{"passes cap out", []bool{true, true, true, true, true, true, true}, 30 * day},
		{"failure at step 1 is forgiven", []bool{true, false}, day},
		{"pass after a forgiven failure advances", []bool{true, false, true}, 3 * day},
		{"repeated failures at step 1 stay on step 1", []bool{true, false, false, false}, day},
		{"failure at step 2 resets to step 1", []bool{true, true, false}, day},
		{"re-climb after a reset", []bool{true, true, false, true}, 3 * day},
		{"failure at step 3 resets to step 1", []bool{true, true, true, false}, day},
		{"lesson phase failures are invisible", []bool{false, false, true}, day},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reviews := make([]Review, len(tt.correct))
			for i, correct := range tt.correct {
				reviews[i] = Review{Correct: correct, ReviewedAt: now.Add(-time.Duration(len(tt.correct)-i) * day)}
			}
			got := Fixed{}.NextDue(reviews, now)
			if !got.Equal(now.Add(tt.want)) {
				t.Errorf("NextDue = %v, want %v", got, now.Add(tt.want))
			}
		})
	}
}
