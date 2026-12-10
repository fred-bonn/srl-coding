// Package runner executes attempt code against a challenge's tests.
// Implementations must treat both the code and the tests as untrusted.
package runner

import (
	"context"

	"github.com/google/uuid"
)

type Result struct {
	Passed  bool
	Output  string // combined stdout and stderr, truncated
	Timeout bool
}

type Runner interface {
	Run(ctx context.Context, userID uuid.UUID, code, testCode string) (Result, error)
}
