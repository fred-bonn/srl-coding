package challengegen

import (
	"context"
	"strings"
)

type Challenge struct {
	Assignment   string `json:"assignment"`
	StartCode    string `json:"starter_code"`
	TestCode     string `json:"test_code"`
	SolutionCode string `json:"solution_code"`
	Difficulty   int    `json:"difficulty"`
	// Topic is set for a seeded challenge only. The generator leaves it
	// empty: a generated challenge belongs to the topic it was asked for.
	Topic string `json:"topic"`
}

func (c Challenge) valid() bool {
	return strings.TrimSpace(c.Assignment) != "" &&
		strings.TrimSpace(c.StartCode) != "" &&
		strings.TrimSpace(c.TestCode) != "" &&
		strings.TrimSpace(c.SolutionCode) != "" &&
		c.Difficulty >= 1 && c.Difficulty <= 10
}

type Generator interface {
	// GenerateChallenge produces a challenge for the topic, distinct
	// from every assignment in existing.
	GenerateChallenge(ctx context.Context, topic string, existing []string) (Challenge, error)
}
