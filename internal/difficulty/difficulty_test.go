package difficulty

import (
	"math"
	"testing"
)

func TestChallengeStartsAtPrior(t *testing.T) {
	if got := Challenge(7, 0, 0); got != 7 {
		t.Fatalf("no attempts = %v, want the prior 7", got)
	}
}

func TestChallengeGlidesTowardObserved(t *testing.T) {
	// Everyone fails (passRate 0, observed difficulty 10), prior 2.
	if got := Challenge(2, 1, 0); got != (5*2+10)/6.0 {
		t.Fatalf("one attempt = %v, want %v", got, (5*2+10)/6.0)
	}
	if got := Challenge(2, 5, 0); got != 6 {
		t.Fatalf("at smoothing = %v, want the midpoint 6", got)
	}
	if got := Challenge(2, 100, 0); math.Abs(got-10) > 0.5 {
		t.Fatalf("many attempts = %v, want ~10", got)
	}
}

func TestLevelStartsAtPrior(t *testing.T) {
	if got := Level(3, 0, 0); got != 3 {
		t.Fatalf("no completed attempts = %v, want the prior 3", got)
	}
}

func TestLevelGlidesTowardHistory(t *testing.T) {
	// Prior 3, completed five challenges averaging 9.
	if got := Level(3, 5, 9); got != 6 {
		t.Fatalf("at smoothing = %v, want the midpoint 6", got)
	}
}
