// Package tui is the terminal client: register/login, the day's work,
// and the lesson and challenge views with editor-tracked solving.
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/fred-bonn/srlcode/internal/client"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	itemStyle  = lipgloss.NewStyle().Padding(0, 1)
	selStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")).Padding(0, 1)
	faintStyle = lipgloss.NewStyle().Faint(true).Padding(0, 1)
)

type screen int

const (
	screenAuth screen = iota
	screenDay
	screenWork
)

type authMode int

const (
	authLogin authMode = iota
	authRegister
)

type authMsg struct{ err error }
type dayMsg struct {
	day client.Today
	err error
}

type dayItem struct {
	lesson  *client.LessonView
	attempt *client.AttemptView
}

type Model struct {
	c     *client.Client
	state *client.State

	width, height int
	screen        screen

	authMode authMode
	email    textinput.Model
	password textinput.Model
	focused  int
	authErr  string
	busy     bool

	day    client.Today
	items  []dayItem
	cursor int

	work *work
}

func New(addr string) *Model {
	email := textinput.New()
	email.Placeholder = "email"
	email.Focus()
	password := textinput.New()
	password.Placeholder = "password"
	password.EchoMode = textinput.EchoPassword
	return &Model{c: client.New(addr), email: email, password: password}
}

func (m *Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.work != nil {
			m.work.Resize(m.width, m.height)
		}
		return m, nil

	case authMsg:
		m.busy = false
		if msg.err != nil {
			m.authErr = msg.err.Error()
			return m, nil
		}
		if err := client.WriteToken(m.c.Token); err != nil {
			m.authErr = err.Error()
			return m, nil
		}
		m.state = client.LoadState()
		m.screen = screenDay
		return m, m.fetchDay()

	case dayMsg:
		m.busy = false
		if msg.err != nil {
			m.authErr = msg.err.Error()
			return m, nil
		}
		m.day = msg.day
		m.buildItems()
		m.cursor = 0
		return m, nil
	}

	switch m.screen {
	case screenAuth:
		return m.updateAuth(msg)
	case screenDay:
		return m.updateDay(msg)
	case screenWork:
		return m.updateWork(msg)
	}
	return m, nil
}

func (m *Model) updateAuth(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "ctrl+t":
			if m.authMode == authLogin {
				m.authMode = authRegister
			} else {
				m.authMode = authLogin
			}
			return m, nil
		case "tab", "shift+tab", "up", "down":
			m.focused = (m.focused + 1) % 2
			if m.focused == 0 {
				m.email.Focus()
				m.password.Blur()
			} else {
				m.email.Blur()
				m.password.Focus()
			}
			return m, nil
		case "enter":
			if m.busy {
				return m, nil
			}
			m.busy = true
			m.authErr = ""
			c, email, password, mode := m.c, m.email.Value(), m.password.Value(), m.authMode
			return m, func() tea.Msg {
				if mode == authRegister {
					if err := c.Register(email, password); err != nil {
						return authMsg{err: err}
					}
				}
				return authMsg{err: c.Login(email, password)}
			}
		}
	}

	var emailCmd, passwordCmd tea.Cmd
	m.email, emailCmd = m.email.Update(msg)
	m.password, passwordCmd = m.password.Update(msg)
	return m, tea.Batch(emailCmd, passwordCmd)
}

func (m *Model) fetchDay() tea.Cmd {
	c, state := m.c, m.state
	return func() tea.Msg {
		day, err := c.Today()
		if err != nil {
			return dayMsg{err: err}
		}
		for _, attempt := range day.OpenAttempts {
			if err := client.WriteWork(attempt.ID, attempt.Code); err != nil {
				return dayMsg{err: err}
			}
			if _, ok := state.Attempts[attempt.ID]; !ok {
				state.Attempts[attempt.ID] = client.AttemptState{}
			}
		}
		if err := state.Save(); err != nil {
			return dayMsg{err: err}
		}
		return dayMsg{day: day}
	}
}

func (m *Model) buildItems() {
	m.items = nil
	if m.day.Lesson != nil {
		m.items = append(m.items, dayItem{lesson: m.day.Lesson})
	}
	for i := range m.day.OpenAttempts {
		attempt := &m.day.OpenAttempts[i]
		// The lesson's own challenge is part of the lesson item, not a
		// separate challenge of the day.
		if m.day.Lesson != nil && attempt.ChallengeID == m.day.Lesson.ChallengeID {
			continue
		}
		m.items = append(m.items, dayItem{attempt: attempt})
	}
}

func (m *Model) updateDay(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}
	case "r":
		m.busy = true
		return m, m.fetchDay()
	case "enter":
		if m.cursor >= len(m.items) {
			return m, nil
		}
		item := m.items[m.cursor]
		switch {
		case item.lesson != nil:
			attempt, ok := m.lessonAttempt(*item.lesson)
			m.work = newWork(m.c, m.state, kindLesson,
				fmt.Sprintf("Lesson %d: %s", item.lesson.Number, item.lesson.ID),
				attempt, item.lesson.Content, m.width, m.height)
			if !ok {
				m.work.attempt = client.AttemptView{}
				m.work.err = fmt.Errorf("no ready challenge for this lesson")
			}
			m.screen = screenWork
		case item.attempt != nil:
			m.work = newWork(m.c, m.state, kindChallenge,
				"Challenge", *item.attempt, item.attempt.LessonContent, m.width, m.height)
			m.screen = screenWork
		}
	}
	return m, nil
}

// lessonAttempt finds the day's open attempt for the lesson's intro
// challenge.
func (m *Model) lessonAttempt(lesson client.LessonView) (client.AttemptView, bool) {
	for _, attempt := range m.day.OpenAttempts {
		if attempt.ChallengeID == lesson.ChallengeID {
			return attempt, true
		}
	}
	return client.AttemptView{}, false
}

func (m *Model) updateWork(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			m.screen = screenDay
			m.work = nil
			m.busy = true
			return m, m.fetchDay()
		case "q":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.work, cmd = m.work.Update(msg)
	return m, cmd
}

func (m *Model) View() string {
	switch m.screen {
	case screenAuth:
		return m.viewAuth()
	case screenDay:
		return m.viewDay()
	case screenWork:
		return m.work.View(m.width)
	}
	return ""
}

func (m *Model) viewAuth() string {
	mode := "login"
	if m.authMode == authRegister {
		mode = "register"
	}
	title := titleStyle.Render("srl-coding — " + mode)
	fields := []string{m.email.View(), m.password.View()}
	view := title + "\n\n" + strings.Join(fields, "\n")
	hints := faintStyle.Render("\ntab: switch field  ctrl+t: toggle login/register  enter: " + mode)
	view += hints
	if m.busy {
		view += "\n\n" + faintStyle.Render("working…")
	}
	if m.authErr != "" {
		view += "\n\n" + errStyle.Render("error: "+m.authErr)
	}
	return view
}

func (m *Model) viewDay() string {
	view := titleStyle.Render("Lessons") + "\n"
	switch {
	case m.day.Lesson != nil:
		for i, item := range m.items {
			if item.lesson == nil {
				continue
			}
			label := fmt.Sprintf("Lesson %d: %s", item.lesson.Number, item.lesson.ID)
			if i == m.cursor {
				view += selStyle.Render("❯ "+label) + "\n"
			} else {
				view += itemStyle.Render("  "+label) + "\n"
			}
		}
	case m.day.CurriculumDone:
		view += faintStyle.Render("  exhausted — no more lessons") + "\n"
	default:
		view += faintStyle.Render("  done for today — the next lesson arrives tomorrow") + "\n"
	}
	view += "\n" + titleStyle.Render("Challenges") + "\n"

	shown := 0
	for i, item := range m.items {
		if item.attempt == nil {
			continue
		}
		shown++
		label := "Challenge: " + assignmentTitle(item.attempt.Assignment)
		if i == m.cursor {
			view += selStyle.Render("❯ "+label) + "\n"
		} else {
			view += itemStyle.Render("  "+label) + "\n"
		}
	}
	if shown == 0 {
		if m.day.DoneForToday {
			view += faintStyle.Render("  nothing left for today — come back tomorrow") + "\n"
		} else {
			view += faintStyle.Render("  none due today") + "\n"
		}
	}
	view += "\n" + faintStyle.Render("↑/↓: choose  enter: open  r: refresh  q: quit")
	return view
}

// assignmentTitle is the assignment's first task line, without the
// generic header.
func assignmentTitle(assignment string) string {
	lines := strings.Split(assignment, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if len(line) > 60 {
			line = line[:60] + "…"
		}
		_ = i
		return line
	}
	return "…"
}
