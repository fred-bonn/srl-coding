package srs

import "time"

// Fixed schedules reviews on a fixed interval ladder. The first step is
// the interval right after the lesson (one day); each pass advances one
// step, and a failure above the first step resets to it. A failure at
// the first step — or in the lesson phase before it — is forgiven: the
// topic stays on the first step and the next pass advances.
type Fixed struct{}

var _ Scheduler = Fixed{}

var fixedLadder = [5]int{1, 3, 7, 14, 30}

func (Fixed) NextDue(reviews []Review, now time.Time) time.Time {
	if len(reviews) == 0 {
		return now
	}
	step := 0
	for _, review := range reviews {
		switch {
		case review.Correct && step == 0:
			step = 1
		case review.Correct:
			step++
		case step > 1:
			step = 1
		}
	}
	days := fixedLadder[min(max(step, 1), len(fixedLadder))-1]
	return now.Add(time.Duration(days) * 24 * time.Hour)
}
