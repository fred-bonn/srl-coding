// Package client is the shared client-side session for the CLI and the
// TUI: API calls, per-attempt work files, and active-solving-time state.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	addr  string
	Token string
}

func New(addr string) *Client {
	return &Client{addr: addr}
}

type LessonView struct {
	ID          string `json:"id"`
	Number      int    `json:"number"`
	Content     string `json:"content"`
	ChallengeID string `json:"challenge_id"`
}

type AttemptView struct {
	ID            string `json:"id"`
	ChallengeID   string `json:"challenge_id"`
	Assignment    string `json:"assignment"`
	Code          string `json:"code"`
	LessonContent string `json:"lesson_content"`
}

type Today struct {
	Lesson       *LessonView   `json:"lesson"`
	OpenAttempts []AttemptView `json:"open_attempts"`
	DoneForToday bool          `json:"done_for_today"`
}

type Report struct {
	Passed       bool   `json:"passed"`
	Output       string `json:"output"`
	Timeout      bool   `json:"timeout"`
	SolutionCode string `json:"solution_code,omitempty"`
}

func (c *Client) Register(email, password string) error {
	_, err := c.request("POST", "/auth/register", map[string]string{"email": email, "password": password})
	return err
}

func (c *Client) Login(email, password string) error {
	raw, err := c.request("POST", "/auth/login", map[string]string{"email": email, "password": password})
	if err != nil {
		return err
	}
	var res struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return fmt.Errorf("parsing login response: %w", err)
	}
	c.Token = res.Token
	return nil
}

func (c *Client) Today() (Today, error) {
	var view Today
	if err := c.getJSON("/today", &view); err != nil {
		return Today{}, err
	}
	return view, nil
}

func (c *Client) SaveCode(attemptID, code string) error {
	_, err := c.request("PUT", "/attempts/"+attemptID+"/code", map[string]string{"code": code})
	return err
}

func (c *Client) Run(attemptID, code string) (Report, error) {
	var report Report
	err := c.postJSON("/attempts/"+attemptID+"/run", map[string]string{"code": code}, &report)
	return report, err
}

func (c *Client) Submit(attemptID, code string, durationSeconds int32) (Report, error) {
	var report Report
	err := c.postJSON("/attempts/"+attemptID+"/submit",
		map[string]any{"code": code, "duration_seconds": durationSeconds}, &report)
	return report, err
}

func (c *Client) CompleteLesson() error {
	_, err := c.request("POST", "/lessons/complete", nil)
	return err
}

func (c *Client) getJSON(path string, out any) error {
	raw, err := c.request("GET", path, nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (c *Client) postJSON(path string, body, out any) error {
	raw, err := c.request("POST", path, body)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (c *Client) request(method, path string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.addr+path, reader)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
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
