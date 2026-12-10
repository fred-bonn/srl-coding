package runner

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const passingTest = `import subprocess
import sys


def test_output():
    result = subprocess.run([sys.executable, "main.py"], capture_output=True, text=True)
    assert "hello" in result.stdout
`

func TestSubprocessPass(t *testing.T) {
	result, err := Subprocess{Timeout: 30 * time.Second}.Run(
		context.Background(), uuid.Nil,
		`print("hello")`,
		passingTest,
	)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Passed || result.Timeout {
		t.Fatalf("expected pass, got %+v", result)
	}
}

func TestSubprocessFail(t *testing.T) {
	result, err := Subprocess{Timeout: 30 * time.Second}.Run(
		context.Background(), uuid.Nil,
		`print("goodbye")`,
		passingTest,
	)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Passed {
		t.Fatal("expected fail")
	}
	if !strings.Contains(result.Output, "hello") {
		t.Fatalf("failure output should show the assertion, got %q", result.Output)
	}
}

func TestSubprocessTimeout(t *testing.T) {
	result, err := Subprocess{Timeout: 3 * time.Second}.Run(
		context.Background(), uuid.Nil,
		`while True:
    pass`,
		passingTest,
	)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Timeout || result.Passed {
		t.Fatalf("expected timeout, got %+v", result)
	}
}
