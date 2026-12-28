package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/fred-bonn/srlcode/internal/client"
)

type workKind int

const (
	kindLesson workKind = iota
	kindChallenge
)

type runMsg struct {
	report client.Report
	err    error
}

type submitMsg struct {
	report client.Report
	err    error
}

type lessonDoneMsg struct{ err error }

type editorTickMsg time.Time

// work is the lesson and challenge view: rendered content above, the
// action bar, and a separate report box below. Run and submit are only
// available while the editor process is open; closing it greys them out
// until the challenge is resumed.
type work struct {
	c       *client.Client
	state   *client.State
	kind    workKind
	title   string
	attempt client.AttemptView

	lessonMD     string
	assignmentMD string
	rendered     string // lesson + assignment, or assignment + refresher

	editor     *client.Editor
	editorOpen bool
	expanded   bool // challenge view: the refresher lesson is expanded
	submitted  bool
	lessonDone bool

	content    viewport.Model
	report     *client.Report
	reportKind string
	busy       bool
	err        error
}

func newWork(c *client.Client, state *client.State, kind workKind, title string, attempt client.AttemptView, lessonMD string, width, height int) *work {
	w := &work{
		c:            c,
		state:        state,
		kind:         kind,
		title:        title,
		attempt:      attempt,
		lessonMD:     lessonMD,
		assignmentMD: attempt.Assignment,
	}
	w.content = viewport.New(width-2, contentHeight(height))
	w.content.KeyMap = viewport.KeyMap{
		PageDown: key.NewBinding(key.WithKeys("pgdn", "pgdown", " ", "f")),
		PageUp:   key.NewBinding(key.WithKeys("pgup", "b")),
		Up:       key.NewBinding(key.WithKeys("up", "k")),
		Down:     key.NewBinding(key.WithKeys("down", "j")),
	}
	w.render(width)
	return w
}

// contentHeight leaves room for the title, action bar, and report box.
func contentHeight(height int) int {
	h := height - 16
	if h < 5 {
		h = 5
	}
	return h
}

func (w *work) render(width int) {
	var body string
	if w.kind == kindLesson {
		body = w.lessonMD + "\n\n" + w.assignmentMD
	} else {
		arrow := "▸"
		if w.expanded {
			arrow = "▾"
		}
		header := fmt.Sprintf("%s Lesson refresher — press e to %s", arrow, map[bool]string{true: "collapse", false: "expand"}[w.expanded])
		body = w.assignmentMD + "\n\n" + header
		if w.expanded {
			body += "\n\n" + w.lessonMD
		}
	}
	w.rendered = renderMarkdown(body, width)
	w.content.SetContent(w.rendered)
}

func (w *work) Resize(width, height int) {
	w.content.Width = width - 2
	w.content.Height = contentHeight(height)
	w.render(width)
}

func (w *work) Update(msg tea.Msg) (*work, tea.Cmd) {
	switch msg := msg.(type) {
	case editorTickMsg:
		if w.editorOpen && !w.editor.Running() {
			w.editorOpen = false
			w.editorClosed()
		}
		if w.editorOpen {
			return w, tea.Tick(time.Second, func(t time.Time) tea.Msg { return editorTickMsg(t) })
		}
		return w, nil
	case runMsg:
		w.busy = false
		if msg.err != nil {
			w.err = msg.err
			return w, nil
		}
		w.err = nil
		w.report = &msg.report
		w.reportKind = "run"
		return w, nil
	case submitMsg:
		w.busy = false
		if msg.err != nil {
			w.err = msg.err
			return w, nil
		}
		w.err = nil
		w.report = &msg.report
		w.reportKind = "submit"
		w.submitted = true
		return w, nil
	case lessonDoneMsg:
		w.busy = false
		if msg.err != nil {
			w.err = msg.err
			return w, nil
		}
		w.err = nil
		w.lessonDone = true
		return w, nil
	}

	key, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmd tea.Cmd
		w.content, cmd = w.content.Update(msg)
		return w, cmd
	}

	switch key.String() {
	case "s":
		return w, w.startOrResume()
	case "r":
		if w.editorOpen && !w.busy && !w.submitted {
			w.busy = true
			attemptID, c := w.attempt.ID, w.c
			return w, func() tea.Msg {
				code, err := client.ReadWork(attemptID)
				if err != nil {
					return runMsg{err: err}
				}
				report, err := c.Run(attemptID, code)
				return runMsg{report: report, err: err}
			}
		}
	case "u":
		if w.editorOpen && !w.busy && !w.submitted {
			w.busy = true
			attemptID, c, state := w.attempt.ID, w.c, w.state
			return w, func() tea.Msg {
				code, err := client.ReadWork(attemptID)
				if err != nil {
					return submitMsg{err: err}
				}
				duration := int32(0)
				if entry, ok := state.Attempts[attemptID]; ok {
					duration = int32(entry.ActiveSeconds + 0.5)
					delete(state.Attempts, attemptID)
					if err := state.Save(); err != nil {
						return submitMsg{err: err}
					}
				}
				report, err := c.Submit(attemptID, code, duration)
				return submitMsg{report: report, err: err}
			}
		}
	case "e":
		if w.kind == kindChallenge {
			w.expanded = !w.expanded
			w.render(w.content.Width + 2)
		}
	case "l":
		if w.kind == kindLesson && !w.lessonDone && !w.busy {
			w.busy = true
			c := w.c
			return w, func() tea.Msg {
				if err := c.CompleteLesson(); err != nil {
					return lessonDoneMsg{err: err}
				}
				return lessonDoneMsg{}
			}
		}
	}
	var cmd tea.Cmd
	w.content, cmd = w.content.Update(msg)
	return w, cmd
}

func (w *work) startOrResume() tea.Cmd {
	if w.editorOpen || w.submitted {
		return nil
	}
	editor, err := client.StartEditor(w.attempt.ID)
	if err != nil {
		w.err = err
		return nil
	}
	w.err = nil
	w.editor = editor
	w.editorOpen = true
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return editorTickMsg(t) })
}

// editorClosed records the solving time and syncs the code to the server.
func (w *work) editorClosed() {
	entry := w.state.Attempts[w.attempt.ID]
	entry.ActiveSeconds += w.editor.Finish()
	w.state.Attempts[w.attempt.ID] = entry
	if err := w.state.Save(); err != nil {
		w.err = err
	}
	if code, err := client.ReadWork(w.attempt.ID); err == nil {
		if err := w.c.SaveCode(w.attempt.ID, code); err != nil {
			w.err = err
		}
	}
}

var (
	actionActive = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	actionFaint  = lipgloss.NewStyle().Faint(true)
	reportBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("8")).Padding(0, 1)
	passStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	failStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("9"))
)

func (w *work) View(width int) string {
	hint := func(key, label string, active bool) string {
		prefix := "  " + key + ": " + label
		if active {
			return actionActive.Render(prefix)
		}
		return actionFaint.Render(prefix)
	}
	startLabel := "start"
	if w.editor != nil && !w.editorOpen && !w.submitted {
		startLabel = "resume"
	}
	actions := hint("s", startLabel, !w.editorOpen && !w.submitted) +
		hint("r", "run", w.editorOpen && !w.submitted) +
		hint("u", "submit", w.editorOpen && !w.submitted) +
		hint("esc", "back", true) +
		hint("q", "quit", true)
	if w.kind == kindLesson {
		actions += hint("l", "lesson done", !w.lessonDone)
	}
	if w.kind == kindChallenge {
		actions += hint("e", "expand", true)
	}

	status := ""
	switch {
	case w.busy:
		status = actionFaint.Render("  working…")
	case w.editorOpen:
		status = actionActive.Render("  ● editing")
	case w.submitted:
		status = actionFaint.Render("  submitted")
	}

	header := titleStyle.Render(w.title) + status
	box := reportBorder.Render(w.content.View())
	out := lipgloss.JoinVertical(lipgloss.Left, header, box, strings.TrimSpace(actions))

	if w.report != nil {
		verdict := failStyle.Render("✗ failed")
		if w.report.Passed {
			verdict = passStyle.Render("✓ passed")
		}
		lines := strings.Split(strings.TrimSpace(w.report.Output), "\n")
		if len(lines) > 12 {
			lines = append(lines[:0], lines[len(lines)-12:]...)
		}
		body := verdict + "\n" + strings.Join(lines, "\n")
		if w.report.SolutionCode != "" {
			body += "\n\nreference solution:\n" + w.report.SolutionCode
		}
		out = lipgloss.JoinVertical(lipgloss.Left, out, "", reportBorder.Render(w.reportKind+" report"), body)
	}
	if w.err != nil {
		out = lipgloss.JoinVertical(lipgloss.Left, out, "", errStyle.Render("error: "+w.err.Error()))
	}
	return out
}
