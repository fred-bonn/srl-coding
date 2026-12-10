package runner

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func ensureImageOrSkip(t *testing.T) {
	t.Helper()
	if err := EnsureImage(context.Background()); err != nil {
		t.Skipf("docker unavailable: %v", err)
	}
}

func TestDockerPass(t *testing.T) {
	ensureImageOrSkip(t)
	result, err := Docker{Timeout: 30 * time.Second}.Run(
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

func TestDockerFail(t *testing.T) {
	ensureImageOrSkip(t)
	result, err := Docker{Timeout: 30 * time.Second}.Run(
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

// The sandbox has no network: the run passes only if the connection
// attempt fails.
func TestDockerNoNetwork(t *testing.T) {
	ensureImageOrSkip(t)
	code := `import socket
try:
    socket.create_connection(("1.1.1.1", 80), timeout=3)
    print("NETWORK OK")
except OSError:
    print("no network")
`
	testCode := `import subprocess
import sys


def test_no_network():
    result = subprocess.run([sys.executable, "main.py"], capture_output=True, text=True)
    assert "NETWORK OK" not in result.stdout
`
	result, err := Docker{Timeout: 30 * time.Second}.Run(context.Background(), uuid.Nil, code, testCode)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Passed {
		t.Fatalf("network appears reachable in the sandbox: %s", result.Output)
	}
}

// The sandbox sees only the throwaway workdir: the run passes only if
// the repo's secrets are not readable.
func TestDockerNoHostFiles(t *testing.T) {
	ensureImageOrSkip(t)
	code := `try:
    with open(".env") as f:
        print("FOUND", f.read())
except OSError:
    print("not visible")
`
	testCode := `import subprocess
import sys


def test_no_host_files():
    result = subprocess.run([sys.executable, "main.py"], capture_output=True, text=True)
    assert "FOUND" not in result.stdout
`
	result, err := Docker{Timeout: 30 * time.Second}.Run(context.Background(), uuid.Nil, code, testCode)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Passed {
		t.Fatalf("host files appear visible in the sandbox: %s", result.Output)
	}
}

func TestDockerTimeout(t *testing.T) {
	ensureImageOrSkip(t)
	result, err := Docker{Timeout: 5 * time.Second}.Run(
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
