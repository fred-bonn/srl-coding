package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/fred-bonn/srlcode/internal/client"
)

const defaultAddr = "http://localhost:8080"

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
		err = connect().CompleteLesson()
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
  SRL_ADDR     server address (default `+defaultAddr+`)
  SRL_SESSION  session token file (default ~/.config/srlcode/session)
  SRL_STATE    solve-session state file (default ~/.config/srlcode/state.json)
  SRL_WORKDIR  local challenge files (default ~/.config/srlcode/work)
  EDITOR       editor opened by start; the process must live while
               editing (GUI editors wait-style, e.g. 'code --wait')
`)
}

func connect() *client.Client {
	c := client.New(addr())
	token, err := client.ReadToken()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: not logged in; run: cli login <email> <password>")
		os.Exit(1)
	}
	c.Token = token
	return c
}

func addr() string {
	if a := os.Getenv("SRL_ADDR"); a != "" {
		return a
	}
	return defaultAddr
}

func register(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: cli register <email> <password>")
	}
	return client.New(addr()).Register(args[0], args[1])
}

func login(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: cli login <email> <password>")
	}
	c := client.New(addr())
	if err := c.Login(args[0], args[1]); err != nil {
		return err
	}
	if err := client.WriteToken(c.Token); err != nil {
		return err
	}
	fmt.Printf("logged in, session saved to %s\n\n", client.SessionPath())
	return day()
}

// day fetches the day's work, stores a local solve file and a session
// entry for every open attempt, and prints the lesson and challenges.
func day() error {
	view, err := connect().Today()
	if err != nil {
		return err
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

	state := client.LoadState()
	for _, attempt := range view.OpenAttempts {
		if err := client.WriteWork(attempt.ID, attempt.Code); err != nil {
			return err
		}
		if _, ok := state.Attempts[attempt.ID]; !ok {
			state.Attempts[attempt.ID] = client.AttemptState{}
		}
		fmt.Printf("  %s  %s\n", attempt.ID[:8], firstLine(attempt.Assignment))
	}
	if len(view.OpenAttempts) > 0 {
		fmt.Println("\nstart one with: cli start <attempt_id>")
	}
	return state.Save()
}

// start opens the attempt's local file in $EDITOR and tracks active
// solving time for as long as the editor runs. Closing the editor
// pauses the timer; starting again resumes it.
func start(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: cli start <attempt_id>")
	}
	attemptID := args[0]
	state := client.LoadState()
	if _, ok := state.Attempts[attemptID]; !ok {
		return fmt.Errorf("no solve session for this attempt; run: cli day")
	}
	elapsed, err := client.RunEditor(attemptID)
	if err != nil {
		return err
	}

	entry := state.Attempts[attemptID]
	entry.ActiveSeconds += elapsed
	state.Attempts[attemptID] = entry
	if err := state.Save(); err != nil {
		return err
	}

	code, err := client.ReadWork(attemptID)
	if err != nil {
		return err
	}
	if err := connect().SaveCode(attemptID, code); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not sync code to the server: %v\n", err)
	}
	fmt.Printf("%.0fs of active solving time\n", entry.ActiveSeconds)
	return nil
}

func runAttempt(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: cli run <attempt_id>")
	}
	code, err := client.ReadWork(args[0])
	if err != nil {
		return err
	}
	report, err := connect().Run(args[0], code)
	if err != nil {
		return err
	}
	printJSON(report)
	return nil
}

func submitAttempt(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: cli submit <attempt_id>")
	}
	attemptID := args[0]
	code, err := client.ReadWork(attemptID)
	if err != nil {
		return err
	}

	duration := int32(0)
	state := client.LoadState()
	if entry, ok := state.Attempts[attemptID]; ok {
		duration = int32(math.Round(entry.ActiveSeconds))
		delete(state.Attempts, attemptID)
		if err := state.Save(); err != nil {
			return err
		}
	}

	report, err := connect().Submit(attemptID, code, duration)
	if err != nil {
		return err
	}
	printJSON(report)
	if err := os.Remove(client.WorkPath(attemptID)); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not remove the local file: %v\n", err)
	}
	fmt.Println("session closed")
	return nil
}

func printJSON(v any) {
	raw, err := json.Marshal(v)
	if err != nil {
		return
	}
	var indented bytes.Buffer
	if json.Indent(&indented, raw, "", "  ") == nil {
		fmt.Println(indented.String())
	} else {
		fmt.Println(string(raw))
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
