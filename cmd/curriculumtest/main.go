// Command curriculum-test walks a test user through every lesson against
// a real server and the Docker sandbox, submitting each challenge's
// reference solution, and reports every failure. It boots its own server
// with a scrubbed environment — no generator API keys — so no LLM is
// called and no credits are spent; reviews reuse the pool.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type attemptView struct {
	ID         string `json:"id"`
	Assignment string `json:"assignment"`
}

type todayView struct {
	Lesson *struct {
		ID     string `json:"id"`
		Number int    `json:"number"`
	} `json:"lesson"`
	OpenAttempts []attemptView `json:"open_attempts"`
	DoneForToday bool          `json:"done_for_today"`
}

type report struct {
	Passed  bool   `json:"passed"`
	Output  string `json:"output"`
	Timeout bool   `json:"timeout"`
}

type seedChallenge struct {
	Assignment   string `json:"assignment"`
	SolutionCode string `json:"solution_code"`
}

type content struct {
	solutions map[string]string // assignment → reference solution
	lessonOf  map[string]string // lesson ID → assignment
	total     int
}

var (
	addr     = flag.String("addr", "http://localhost:8123", "address of the server the harness boots")
	email    = flag.String("email", "curriculum-test@example.com", "test user email")
	password = flag.String("password", "password123", "test user password")
	server   = flag.String("server", "./bin/srl-server", "server binary to boot")
	lessons  = flag.String("lessons", "data/lessons/python", "lesson content directory")
	seedDir  = flag.String("seed", "cmd/seed/data", "seed challenge directory")
	maxDays  = flag.Int("max-days", 250, "stop after this many walked days")

	token    string
	running  *exec.Cmd
	client   = &http.Client{Timeout: 60 * time.Second}
	failures []string
	reported = map[string]bool{}
)

func main() {
	flag.Parse()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fatal("DATABASE_URL is not set")
	}
	loaded, err := loadContent(*lessons, *seedDir)
	if err != nil {
		fatal(err)
	}

	baseEnv := []string{
		"DATABASE_URL=" + dsn,
		"ADDR=" + strings.TrimPrefix(*addr, "http://"),
		"LESSONS_DIR=" + *lessons,
	}
	for _, kv := range os.Environ() {
		// The server needs to find docker and its config; everything else
		// is deliberately dropped so no generator API key leaks in.
		for _, keep := range []string{"PATH=", "HOME=", "TERM="} {
			if strings.HasPrefix(kv, keep) {
				baseEnv = append(baseEnv, kv)
			}
		}
	}

	// Phase 1: register the user before TEST_USERS is resolved at boot.
	srv, logs, err := boot(baseEnv)
	if err != nil {
		fatal(fmt.Errorf("booting server: %w\n%s", err, tail(logs)))
	}
	if err := register(); err != nil {
		fatal(err)
	}
	stop(srv)

	// Phase 2: the harness user is a test user, so finished days jump.
	srv, logs, err = boot(append(baseEnv, "TEST_USERS="+*email))
	if err != nil {
		fatal(fmt.Errorf("booting server: %w\n%s", err, tail(logs)))
	}
	running = srv
	if err := login(); err != nil {
		fatal(err)
	}

	lessonsDone, verified, days := walk(loaded)
	fmt.Printf("\nwalked %d days, %d/%d lessons completed\n", days, lessonsDone, loaded.total)
	if verified {
		fmt.Println("post-curriculum review day reached and passed")
	}
	if len(failures) > 0 {
		fmt.Println("\nfailures:")
		for _, f := range failures {
			fmt.Println("  - " + f)
		}
		finish(1)
	}
	if !verified {
		fmt.Println("\nwarning: the post-curriculum review day was never reached")
		finish(1)
	}
	fmt.Println("curriculum OK")
	finish(0)
}

// finish stops the booted server and exits; os.Exit alone would leak it.
func finish(code int) {
	if running != nil {
		stop(running)
	}
	os.Exit(code)
}

// walk submits every open attempt of every day the test user lands on,
// then completes the day's lesson. It stops once the curriculum is done
// and a day of reviews has passed, proving the post-lesson flow.
func walk(c *content) (lessonsDone int, verified bool, days int) {
	var stats [4]int // intro passed, intro failed, review passed, review failed
	for ; days < *maxDays; days++ {
		var view todayView
		if err := getJSON("/today", &view); err != nil {
			fatal(err)
		}
		if days == 0 && view.Lesson != nil && view.Lesson.Number > 1 {
			fmt.Printf("note: user has prior progress (lesson %d); run make seed for a fresh walk\n", view.Lesson.Number)
			lessonsDone = view.Lesson.Number - 1
		}

		submitted := 0
		for _, attempt := range view.OpenAttempts {
			solution, ok := c.solutions[normalize(attempt.Assignment)]
			if !ok {
				record(attempt, "no reference solution found", "")
				continue
			}
			intro := view.Lesson != nil && normalize(attempt.Assignment) == c.lessonOf[view.Lesson.ID]

			var run report
			if err := postJSON("/attempts/"+attempt.ID+"/run", map[string]string{"code": solution}, &run); err != nil {
				record(attempt, "run request failed", err.Error())
			} else if !run.Passed {
				record(attempt, "reference solution fails on run", run.Output)
			}

			var submit report
			if err := postJSON("/attempts/"+attempt.ID+"/submit", map[string]any{"code": solution, "duration_seconds": 60}, &submit); err != nil {
				record(attempt, "submit request failed", err.Error())
				continue
			}
			if intro {
				count(&stats, 0, submit.Passed)
			} else {
				count(&stats, 2, submit.Passed)
			}
			if !submit.Passed {
				record(attempt, "reference solution fails on submit", submit.Output)
			}
			submitted++
		}

		if view.Lesson != nil {
			if _, err := request("POST", "/lessons/complete", nil); err != nil {
				fatal(fmt.Errorf("completing lesson %s: %w", view.Lesson.ID, err))
			}
			lessonsDone++
		}
		if view.Lesson == nil && lessonsDone >= c.total && submitted > 0 {
			fmt.Printf("intro submissions: %d passed, %d failed\n", stats[0], stats[1])
			fmt.Printf("review submissions: %d passed, %d failed\n", stats[2], stats[3])
			return lessonsDone, true, days + 1
		}
	}
	fmt.Printf("intro submissions: %d passed, %d failed\n", stats[0], stats[1])
	fmt.Printf("review submissions: %d passed, %d failed\n", stats[2], stats[3])
	return lessonsDone, false, days
}

func count(stats *[4]int, base int, passed bool) {
	if passed {
		stats[base]++
	} else {
		stats[base+1]++
	}
}

// record appends a failure once per challenge, so a broken lesson's
// recurring reviews do not drown the report.
func record(attempt attemptView, reason, output string) {
	if reported[attempt.Assignment] {
		return
	}
	reported[attempt.Assignment] = true
	line := strings.ReplaceAll(strings.TrimSpace(attempt.Assignment), "\n", " ")
	if len(line) > 70 {
		line = line[:70] + "…"
	}
	detail := strings.ReplaceAll(strings.TrimSpace(output), "\n", " ")
	if len(detail) > 200 {
		detail = detail[:200] + "…"
	}
	failures = append(failures, fmt.Sprintf("%s — %s\n    %s", line, reason, detail))
}

func loadContent(lessonsDir, seedDir string) (*content, error) {
	c := &content{solutions: map[string]string{}, lessonOf: map[string]string{}}
	lang := filepath.Base(lessonsDir)
	entries, err := os.ReadDir(lessonsDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(lessonsDir, entry.Name())
		assignment, err := os.ReadFile(filepath.Join(dir, "assignment.md"))
		if err != nil {
			return nil, fmt.Errorf("lesson %s: %w", entry.Name(), err)
		}
		if strings.TrimSpace(string(assignment)) == "" {
			return nil, fmt.Errorf("lesson %s has an empty assignment", entry.Name())
		}
		solution, err := os.ReadFile(filepath.Join(dir, "solution_code.py"))
		if err != nil {
			return nil, fmt.Errorf("lesson %s: %w", entry.Name(), err)
		}
		c.solutions[normalize(string(assignment))] = string(solution)
		c.lessonOf[lang+"-"+entry.Name()] = normalize(string(assignment))
		c.total++
	}

	seeds, err := os.ReadDir(seedDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range seeds {
		raw, err := os.ReadFile(filepath.Join(seedDir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var challenge seedChallenge
		if err := json.Unmarshal(raw, &challenge); err != nil {
			return nil, fmt.Errorf("seed %s: %w", entry.Name(), err)
		}
		c.solutions[normalize(challenge.Assignment)] = challenge.SolutionCode
	}
	return c, nil
}

func normalize(s string) string {
	return strings.TrimSpace(s)
}

func boot(env []string) (*exec.Cmd, *bytes.Buffer, error) {
	// Refuse to boot against a port some stale server still holds,
	// which would silently absorb every request.
	listen := strings.TrimPrefix(*addr, "http://")
	probe, err := net.Listen("tcp", listen)
	if err != nil {
		return nil, nil, fmt.Errorf("%s is already in use; kill the stale server on it", listen)
	}
	_ = probe.Close()

	logs := &bytes.Buffer{}
	cmd := exec.Command(*server)
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = io.MultiWriter(logs, os.Stderr), io.MultiWriter(logs, os.Stderr)
	if err := cmd.Start(); err != nil {
		return nil, logs, err
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		res, err := http.Get(*addr + "/today")
		if err == nil {
			res.Body.Close()
			return cmd, logs, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return nil, logs, fmt.Errorf("server did not come up within 30s")
}

func stop(cmd *exec.Cmd) {
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
}

func register() error {
	token = ""
	_, err := request("POST", "/auth/register", map[string]string{"email": *email, "password": *password})
	if err != nil && !strings.Contains(err.Error(), "409") {
		return err
	}
	return nil
}

func login() error {
	token = ""
	raw, err := request("POST", "/auth/login", map[string]string{"email": *email, "password": *password})
	if err != nil {
		return err
	}
	var res struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return err
	}
	token = res.Token
	return nil
}

func getJSON(path string, out any) error {
	raw, err := request("GET", path, nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func postJSON(path string, body, out any) error {
	raw, err := request("POST", path, body)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func request(method, path string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, *addr+path, reader)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("%s: %s", res.Status, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}

func tail(logs *bytes.Buffer) string {
	s := logs.String()
	if len(s) > 2000 {
		s = s[len(s)-2000:]
	}
	return s
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, "error:", v)
	finish(1)
}
