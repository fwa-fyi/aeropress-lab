package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Coffee-inspired palette.
var (
	colAccent  = lipgloss.Color("#E8B974") // crema
	colAccent2 = lipgloss.Color("#C68B59") // roasted
	colText    = lipgloss.Color("#EDE0D4")
	colDim     = lipgloss.Color("#9A897A")
	colGood    = lipgloss.Color("#8FC07C")
	colWarn    = lipgloss.Color("#E8C468")
	colBad     = lipgloss.Color("#E4674C")
	colPanel   = lipgloss.Color("#6B5443")
	colInk     = lipgloss.Color("#2B1D0E")

	styleTitle       = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	styleTabActive   = lipgloss.NewStyle().Bold(true).Foreground(colInk).Background(colAccent).Padding(0, 1)
	styleTabInactive = lipgloss.NewStyle().Foreground(colDim).Padding(0, 1)
	stylePanel       = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colPanel).Padding(0, 1)
	styleLabel       = lipgloss.NewStyle().Foreground(colAccent2)
	styleValue       = lipgloss.NewStyle().Foreground(colText)
	styleHint        = lipgloss.NewStyle().Foreground(colDim)
	styleGood        = lipgloss.NewStyle().Foreground(colGood)
	styleWarn        = lipgloss.NewStyle().Foreground(colWarn)
	styleBad         = lipgloss.NewStyle().Foreground(colBad)
	styleSection     = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	styleFooter      = lipgloss.NewStyle().Foreground(colDim)
	styleStatus      = lipgloss.NewStyle().Foreground(colGood).Bold(true)
	styleErr         = lipgloss.NewStyle().Foreground(colBad).Bold(true)
	styleSelRow      = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleSelValue    = lipgloss.NewStyle().Foreground(colInk).Background(colAccent).Bold(true)
	styleBarOn       = lipgloss.NewStyle().Foreground(colAccent)
	styleBarOff      = lipgloss.NewStyle().Foreground(colDim)
	stylePickTitle   = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stylePickDesc    = lipgloss.NewStyle().Foreground(colDim)
	stylePickSelT    = lipgloss.NewStyle().Bold(true).Foreground(colInk).Background(colAccent)
	stylePickSelD    = lipgloss.NewStyle().Foreground(colInk).Background(colAccent2)
)

// scoreBar renders a 1..7 score as a seven-cell bar, e.g. "████░░░░░░░░░░".
func scoreBar(v int) string {
	if v > 7 {
		v = 7
	}
	if v < 0 {
		v = 0
	}
	return styleBarOn.Render(strings.Repeat("█", v)) + styleBarOff.Render(strings.Repeat("░", 7-v))
}

// padRight pads a label to a fixed display width.
func padRight(s string, w int) string {
	dw := lipgloss.Width(s)
	if dw >= w {
		return s
	}
	return s + strings.Repeat(" ", w-dw)
}

// fmtRatio renders a ratio number without a trailing ".0": 15.0 -> "15", 14.7 -> "14.7".
func fmtRatio(v float64) string {
	return strings.TrimSuffix(fmt.Sprintf("%.1f", v), ".0")
}

// truncate cuts a string to at most w visible cells, appending an ellipsis.
func truncate(s string, w int) string {
	if w <= 0 || lipgloss.Width(s) <= w {
		return s
	}
	runes := []rune(s)
	if len(runes) <= w {
		return s
	}
	return string(runes[:w-1]) + "…"
}

// wrapText performs simple word wrapping at width w.
func wrapText(s string, w int) string {
	s = strings.Join(strings.Fields(s), " ")
	if w <= 0 {
		return s
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	var lines []string
	cur := words[0]
	for _, word := range words[1:] {
		if lipgloss.Width(cur)+1+lipgloss.Width(word) <= w {
			cur += " " + word
		} else {
			lines = append(lines, cur)
			cur = word
		}
	}
	lines = append(lines, cur)
	return strings.Join(lines, "\n")
}

// wrapIndent wraps s and indents every line after the first.
func wrapIndent(s string, w int) string {
	lines := strings.Split(wrapText(s, w), "\n")
	for i := 1; i < len(lines); i++ {
		lines[i] = "    " + lines[i]
	}
	return strings.Join(lines, "\n")
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
