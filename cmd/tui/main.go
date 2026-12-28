package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/fred-bonn/srlcode/internal/tui"
)

const defaultAddr = "http://localhost:8080"

func main() {
	addr := os.Getenv("SRL_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	if _, err := tea.NewProgram(tui.New(addr), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
