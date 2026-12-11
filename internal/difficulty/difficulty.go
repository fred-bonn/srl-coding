// Package difficulty estimates how hard a challenge is for a learner,
// blending a prior (authored or LLM difficulty) with observed outcomes.
// The blend weight grows with the number of attempts, so estimates
// start at the prior and glide toward reality.
package difficulty

// smoothing is the number of attempts at which prior and observed
// carry equal weight.
const smoothing = 5.0

// Challenge blends a challenge's prior difficulty with its observed
// pass rate; observed difficulty is 10 * (1 - passRate).
func Challenge(prior float64, attempts int, passRate float64) float64 {
	return blend(prior, (1-passRate)*10, attempts)
}

// Level blends a learner's prior level with the average difficulty of
// the challenges they have completed.
func Level(prior float64, attempts int, avgDifficulty float64) float64 {
	return blend(prior, avgDifficulty, attempts)
}

func blend(prior, observed float64, attempts int) float64 {
	n := float64(attempts)
	return (smoothing*prior + n*observed) / (smoothing + n)
}
