package runner

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/google/uuid"
)

//go:embed Dockerfile
var dockerfile []byte

const (
	runnerImage   = "srlcode-runner"
	pidsLimit     = "64"
	memoryLimit   = "512m"
	tmpfsLimit    = "64m"
	sandboxUser   = "65534:65534"
	pytestNoCache = "-p no:cacheprovider"
)

// Docker executes code in a throwaway container: no network, read-only
// root filesystem and workdir, non-root user, memory and process caps.
type Docker struct {
	Timeout time.Duration
}

var _ Runner = Docker{}

// EnsureImage builds the runner image if it does not exist yet.
func EnsureImage(ctx context.Context) error {
	inspect := exec.CommandContext(ctx, "docker", "image", "inspect", runnerImage)
	if err := inspect.Run(); err == nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "srl-image-*")
	if err != nil {
		return fmt.Errorf("creating image dir: %w", err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(dir+"/Dockerfile", dockerfile, 0o644); err != nil {
		return fmt.Errorf("writing Dockerfile: %w", err)
	}
	build := exec.CommandContext(ctx, "docker", "build", "-q", "-t", runnerImage, dir)
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("building %s: %w: %s", runnerImage, err, truncate(out))
	}
	return nil
}

func (d Docker) Run(ctx context.Context, userID uuid.UUID, code, testCode string) (Result, error) {
	if d.Timeout == 0 {
		d.Timeout = defaultTimeout
	}
	dir, err := os.MkdirTemp("", "srl-run-*")
	if err != nil {
		return Result{}, fmt.Errorf("creating workdir: %w", err)
	}
	defer os.RemoveAll(dir)
	// The container runs as an unprivileged user; make the workdir
	// traversable and the files readable for it.
	if err := os.Chmod(dir, 0o755); err != nil {
		return Result{}, fmt.Errorf("chmod workdir: %w", err)
	}
	if err := os.WriteFile(dir+"/main.py", []byte(code), 0o644); err != nil {
		return Result{}, fmt.Errorf("writing code: %w", err)
	}
	if err := os.WriteFile(dir+"/test_code.py", []byte(testCode), 0o644); err != nil {
		return Result{}, fmt.Errorf("writing tests: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, d.Timeout)
	defer cancel()
	name := "srl-run-" + uuid.NewString()[:8]
	cmd := exec.CommandContext(ctx,
		"docker", "run", "--rm", "--name", name,
		"--network", "none",
		"--read-only",
		"--tmpfs", "/tmp:rw,size="+tmpfsLimit,
		"--user", sandboxUser,
		"--memory", memoryLimit,
		"--pids-limit", pidsLimit,
		"-v", dir+":/work:ro",
		"-w", "/work",
		"-e", "PYTHONDONTWRITEBYTECODE=1",
		runnerImage,
		"python3", "-m", "pytest", "test_code.py", "-q", pytestNoCache,
	)
	cmd.Cancel = func() error {
		// The docker CLI outlives the container, so kill the container
		// explicitly, then the CLI.
		_ = exec.Command("docker", "kill", name).Run()
		_ = exec.Command("docker", "rm", name).Run()
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return Result{Output: truncate(out), Timeout: true}, nil
	}
	if err != nil && !isExitError(err) {
		return Result{}, fmt.Errorf("running tests: %w", err)
	}
	return Result{Passed: err == nil, Output: truncate(out)}, nil
}
