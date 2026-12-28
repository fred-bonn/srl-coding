package client

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConfigDir is the root of the client's local state, overridable piece
// by piece through SRL_SESSION, SRL_STATE, and SRL_WORKDIR.
func ConfigDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "."
	}
	return filepath.Join(dir, "srlcode")
}

func SessionPath() string {
	if p := os.Getenv("SRL_SESSION"); p != "" {
		return p
	}
	return filepath.Join(ConfigDir(), "session")
}

func ReadToken() (string, error) {
	raw, err := os.ReadFile(SessionPath())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func WriteToken(token string) error {
	if err := os.MkdirAll(filepath.Dir(SessionPath()), 0o700); err != nil {
		return err
	}
	return os.WriteFile(SessionPath(), []byte(token), 0o600)
}

type AttemptState struct {
	ActiveSeconds float64 `json:"active_seconds"`
}

// State tracks active solving time per attempt across client restarts.
type State struct {
	Attempts map[string]AttemptState `json:"attempts"`
}

func StatePath() string {
	if p := os.Getenv("SRL_STATE"); p != "" {
		return p
	}
	return filepath.Join(ConfigDir(), "state.json")
}

func LoadState() *State {
	state := &State{Attempts: map[string]AttemptState{}}
	raw, err := os.ReadFile(StatePath())
	if err != nil {
		return state
	}
	if err := json.Unmarshal(raw, state); err != nil {
		return &State{Attempts: map[string]AttemptState{}}
	}
	if state.Attempts == nil {
		state.Attempts = map[string]AttemptState{}
	}
	return state
}

func (s *State) Save() error {
	if err := os.MkdirAll(filepath.Dir(StatePath()), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(StatePath(), raw, 0o600)
}

func WorkPath(attemptID string) string {
	if d := os.Getenv("SRL_WORKDIR"); d != "" {
		return filepath.Join(d, attemptID+".py")
	}
	return filepath.Join(ConfigDir(), "work", attemptID+".py")
}

// WriteWork stores the attempt's editor file, keeping any local edits.
func WriteWork(attemptID, code string) error {
	path := WorkPath(attemptID)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(code), 0o644)
}

func ReadWork(attemptID string) (string, error) {
	code, err := os.ReadFile(WorkPath(attemptID))
	if os.IsNotExist(err) {
		return "", fmt.Errorf("no local file for this attempt; fetch the day first")
	}
	return string(code), err
}
