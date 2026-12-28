package tui

import (
	"strings"

	"github.com/charmbracelet/glamour"
)

// renderMarkdown renders content for a box of the given inner width,
// falling back to the raw text when rendering fails.
func renderMarkdown(content string, width int) string {
	if strings.TrimSpace(content) == "" {
		return ""
	}
	wrap := width - 2 // box padding and border
	if wrap < 40 {
		wrap = 40
	}
	renderer, err := glamour.NewTermRenderer(glamour.WithAutoStyle(), glamour.WithWordWrap(wrap))
	if err != nil {
		return content
	}
	rendered, err := renderer.Render(content)
	if err != nil {
		return content
	}
	return strings.TrimSpace(rendered)
}
