package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/google/uuid"
)

const (
	defaultTimeout   = 15 * time.Second
	cpuLimitSeconds  = 10
	memoryLimitBytes = 512 << 20
	maxOutputBytes   = 64 << 10
)

// Subprocess runs code in a plain child process with an address-space
// cap, a CPU limit, and a wall-clock timeout. It is NOT a sandbox: user
// code can still read files and reach the network. Swap in an isolated
// Runner before exposing the server to real users.
type Subprocess struct {
	Timeout time.Duration
}

var _ Runner = Subprocess{}

func (s Subprocess) Run(ctx context.Context, userID uuid.UUID, code, testCode string) (Result, error) {
	if s.Timeout == 0 {
		s.Timeout = defaultTimeout
	}
	dir, err := os.MkdirTemp("", "srl-run-*")
	if err != nil {
		return Result{}, fmt.Errorf("creating workdir: %w", err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(dir+"/main.py", []byte(code), 0o600); err != nil {
		return Result{}, fmt.Errorf("writing code: %w", err)
	}
	if err := os.WriteFile(dir+"/test_code.py", []byte(testCode), 0o600); err != nil {
		return Result{}, fmt.Errorf("writing tests: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx,
		"prlimit",
		fmt.Sprintf("--cpu=%d", cpuLimitSeconds),
		fmt.Sprintf("--as=%d", memoryLimitBytes),
		"python3", "-m", "pytest", "test_code.py", "-q",
	)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return Result{Output: truncate(out), Timeout: true}, nil
	}
	if err != nil && !isExitError(err) {
		return Result{}, fmt.Errorf("running tests: %w", err)
	}
	return Result{Passed: err == nil, Output: truncate(out)}, nil
}

func isExitError(err error) bool {
	var exitErr *exec.ExitError
	return errors.As(err, &exitErr)
}

func truncate(out []byte) string {
	if len(out) > maxOutputBytes {
		return string(out[:maxOutputBytes]) + "\n... output truncated"
	}
	return string(out)
}
