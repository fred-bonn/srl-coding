package client

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// The editor process must live while the user edits: GUI editors need
// wait-style invocation (e.g. `code --wait`), terminal editors a
// separate window or pane. Active solving time is the process lifetime.

// RunEditor launches the editor and blocks until it exits, returning
// the seconds elapsed.
func RunEditor(attemptID string) (float64, error) {
	editor, err := StartEditor(attemptID)
	if err != nil {
		return 0, err
	}
	if err := editor.cmd.Wait(); err != nil && editor.cmd.ProcessState == nil {
		return 0, err
	}
	return time.Since(editor.begin).Seconds(), nil
}

// Editor is a launched, non-blocking editor process.
type Editor struct {
	cmd   *exec.Cmd
	begin time.Time
}

// StartEditor launches the user's editor on the attempt's work file.
func StartEditor(attemptID string) (*Editor, error) {
	fields := strings.Fields(os.Getenv("EDITOR"))
	if len(fields) == 0 {
		return nil, fmt.Errorf("set $EDITOR to your preferred editor")
	}
	if _, err := os.Stat(WorkPath(attemptID)); err != nil {
		return nil, fmt.Errorf("no local file for this attempt; fetch the day first")
	}
	cmd := exec.Command(fields[0], append(fields[1:], WorkPath(attemptID))...)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("launching editor: %w", err)
	}
	return &Editor{cmd: cmd, begin: time.Now()}, nil
}

// Running reports whether the editor process is still alive.
func (e *Editor) Running() bool {
	if e == nil || e.cmd.ProcessState != nil {
		return false
	}
	// A killed process keeps a nil ProcessState until Wait; probe it.
	return e.cmd.Process.Signal(syscall.Signal(0)) == nil
}

// Finish returns the seconds the editor ran.
func (e *Editor) Finish() float64 {
	if e == nil {
		return 0
	}
	return time.Since(e.begin).Seconds()
}
