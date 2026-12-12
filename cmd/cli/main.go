package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const defaultAddr = "http://localhost:8080"

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type codeRequest struct {
	Code string `json:"code"`
}

type submitRequest struct {
	Code            string `json:"code"`
	DurationSeconds int32  `json:"duration_seconds"`
}

type attemptState struct {
	ActiveSeconds float64 `json:"active_seconds"`
}

type stateFile struct {
	Attempts map[string]attemptState `json:"attempts"`
}

type todayView struct {
	Lesson *struct {
		ID      string `json:"id"`
		Number  int    `json:"number"`
		Content string `json:"content"`
	} `json:"lesson"`
	Queue []struct {
		TopicID string `json:"topic_id"`
		Name    string `json:"name"`
	} `json:"queue"`
	OpenAttempts []struct {
		ID          string `json:"id"`
		ChallengeID string `json:"challenge_id"`
		Assignment  string `json:"assignment"`
		Code        string `json:"code"`
	} `json:"open_attempts"`
	DoneForToday bool `json:"done_for_today"`
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "register":
		err = register(os.Args[2:])
	case "login":
		err = login(os.Args[2:])
	case "day":
		err = day()
	case "start":
		err = start(os.Args[2:])
	case "run":
		err = runAttempt(os.Args[2:])
	case "submit":
		err = submitAttempt(os.Args[2:])
	case "lesson":
		err = call(mustToken(), "POST", "/lessons/complete", nil)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: cli <command> [args]

commands:
  register <email> <password>
  login <email> <password>   logs in and fetches the day
  day                        the day's lesson and challenges
  start <attempt_id>         opens the challenge in $EDITOR, tracking
                             active solving time while it is open
  run <attempt_id>           runs the current code, prints the report
  submit <attempt_id>        submits the code and accumulated active time
  lesson                    marks the day's lesson as completed

environment:
  SRL_ADDR    server address (default `+defaultAddr+`)
  SRL_SESSION session token file (default ~/.config/srlcode/session)
  SRL_STATE   solve-session state file (default ~/.config/srlcode/state.json)
  SRL_WORKDIR local challenge files (default ~/.config/srlcode/work)
  EDITOR      editor opened by start
`)
}

func register(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: cli register <email> <password>")
	}
	body, err := json.Marshal(loginRequest{Email: args[0], Password: args[1]})
	if err != nil {
		return err
	}
	return call("", "POST", "/auth/register", body)
}

func login(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: cli login <email> <password>")
	}
	body, err := json.Marshal(loginRequest{Email: args[0], Password: args[1]})
	if err != nil {
		return err
	}
	raw, err := exchange("", "POST", "/auth/login", body)
	if err != nil {
		return err
	}
	var res struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return fmt.Errorf("parsing login response: %w", err)
	}
	if err := writeToken(res.Token); err != nil {
		return err
	}
	fmt.Printf("logged in, session saved to %s\n\n", sessionPath())
	return day()
}

// day fetches the day's work, stores a local solve file and a session
// entry for every open attempt, and prints the lesson and challenges.
func day() error {
	raw, err := exchange(mustToken(), "GET", "/today", nil)
	if err != nil {
		return err
	}
	var view todayView
	if err := json.Unmarshal(raw, &view); err != nil {
		return fmt.Errorf("parsing today: %w", err)
	}

	if view.Lesson != nil {
		fmt.Printf("--- lesson %d: %s ---\n\n", view.Lesson.Number, view.Lesson.ID)
		fmt.Println(view.Lesson.Content)
		fmt.Println()
	}
	if view.DoneForToday {
		fmt.Println("nothing left for today — come back tomorrow")
		return nil
	}

	state := loadState()
	for _, attempt := range view.OpenAttempts {
		path := workPath(attempt.ID)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(path, []byte(attempt.Code), 0o644); err != nil {
				return err
			}
		}
		if _, ok := state.Attempts[attempt.ID]; !ok {
			state.Attempts[attempt.ID] = attemptState{}
		}
		fmt.Printf("  %s  %s\n", attempt.ID[:8], firstLine(attempt.Assignment))
	}
	if len(view.OpenAttempts) > 0 {
		fmt.Println("\nstart one with: cli start <attempt_id>")
	}
	return saveState(state)
}

// start opens the attempt's local file in $EDITOR and tracks active
// solving time for as long as the editor runs. Closing the editor
// pauses the timer; starting again resumes it.
func start(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: cli start <attempt_id>")
	}
	attemptID := args[0]
	state := loadState()
	if _, ok := state.Attempts[attemptID]; !ok {
		return fmt.Errorf("no solve session for this attempt; run: cli day")
	}
	editor := os.Getenv("EDITOR")
	if editor == "" {
		return fmt.Errorf("set $EDITOR to your preferred editor")
	}

	path := workPath(attemptID)
	begin := time.Now()
	cmd := exec.Command(editor, path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	runErr := cmd.Run()

	entry := state.Attempts[attemptID]
	entry.ActiveSeconds += time.Since(begin).Seconds()
	state.Attempts[attemptID] = entry
	if err := saveState(state); err != nil {
		return err
	}
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "warning: editor exited with: %v\n", runErr)
	}

	code, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	body, err := json.Marshal(codeRequest{Code: string(code)})
	if err != nil {
		return err
	}
	if _, err := exchange(mustToken(), "PUT", "/attempts/"+attemptID+"/code", body); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not sync code to the server: %v\n", err)
	}
	fmt.Printf("%.0fs of active solving time\n", entry.ActiveSeconds)
	return nil
}

func runAttempt(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: cli run <attempt_id>")
	}
	code, err := readWork(args[0])
	if err != nil {
		return err
	}
	body, err := json.Marshal(codeRequest{Code: code})
	if err != nil {
		return err
	}
	return call(mustToken(), "POST", "/attempts/"+args[0]+"/run", body)
}

func submitAttempt(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: cli submit <attempt_id>")
	}
	attemptID := args[0]
	code, err := readWork(attemptID)
	if err != nil {
		return err
	}

	duration := int32(0)
	state := loadState()
	if entry, ok := state.Attempts[attemptID]; ok {
		duration = int32(math.Round(entry.ActiveSeconds))
		delete(state.Attempts, attemptID)
		if err := saveState(state); err != nil {
			return err
		}
	}

	body, err := json.Marshal(submitRequest{Code: code, DurationSeconds: duration})
	if err != nil {
		return err
	}
	if err := call(mustToken(), "POST", "/attempts/"+attemptID+"/submit", body); err != nil {
		return err
	}
	if err := os.Remove(workPath(attemptID)); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not remove the local file: %v\n", err)
	}
	fmt.Println("session closed")
	return nil
}

func readWork(attemptID string) (string, error) {
	code, err := os.ReadFile(workPath(attemptID))
	if os.IsNotExist(err) {
		return "", fmt.Errorf("no local file for this attempt; run: cli day")
	}
	return string(code), err
}

func call(token, method, path string, body []byte) error {
	raw, err := exchange(token, method, path, body)
	if err != nil {
		return err
	}
	if len(raw) > 0 {
		var indented bytes.Buffer
		if json.Indent(&indented, raw, "", "  ") == nil {
			fmt.Println(indented.String())
		} else {
			fmt.Println(string(raw))
		}
	}
	return nil
}

func exchange(token, method, path string, body []byte) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, addr()+path, reader)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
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

func addr() string {
	if a := os.Getenv("SRL_ADDR"); a != "" {
		return a
	}
	return defaultAddr
}

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "."
	}
	return filepath.Join(dir, "srlcode")
}

func sessionPath() string {
	if p := os.Getenv("SRL_SESSION"); p != "" {
		return p
	}
	return filepath.Join(configDir(), "session")
}

func writeToken(token string) error {
	if err := os.MkdirAll(filepath.Dir(sessionPath()), 0o700); err != nil {
		return err
	}
	return os.WriteFile(sessionPath(), []byte(token), 0o600)
}

func mustToken() string {
	raw, err := os.ReadFile(sessionPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: not logged in; run: cli login <email> <password>")
		os.Exit(1)
	}
	return strings.TrimSpace(string(raw))
}

func statePath() string {
	if p := os.Getenv("SRL_STATE"); p != "" {
		return p
	}
	return filepath.Join(configDir(), "state.json")
}

func workPath(attemptID string) string {
	if d := os.Getenv("SRL_WORKDIR"); d != "" {
		return filepath.Join(d, attemptID+".py")
	}
	return filepath.Join(configDir(), "work", attemptID+".py")
}

func loadState() *stateFile {
	state := &stateFile{Attempts: map[string]attemptState{}}
	raw, err := os.ReadFile(statePath())
	if err != nil {
		return state
	}
	if err := json.Unmarshal(raw, state); err != nil {
		fmt.Fprintf(os.Stderr, "warning: ignoring unreadable state file %s: %v\n", statePath(), err)
		return &stateFile{Attempts: map[string]attemptState{}}
	}
	if state.Attempts == nil {
		state.Attempts = map[string]attemptState{}
	}
	return state
}

func saveState(state *stateFile) error {
	if err := os.MkdirAll(filepath.Dir(statePath()), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(), raw, 0o600)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
