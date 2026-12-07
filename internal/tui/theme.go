package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

type palette struct{ Accent, Fg, Muted, Faint, Border, Sel, OK, Err, New color.Color }

var dark = palette{
	Accent: lipgloss.Color("#6FD3C4"), Fg: lipgloss.Color("#E4EBEA"), Muted: lipgloss.Color("#8FA09E"),
	Faint: lipgloss.Color("#566664"), Border: lipgloss.Color("#26332F"), Sel: lipgloss.Color("#16211F"),
	OK: lipgloss.Color("#8FD6A0"), Err: lipgloss.Color("#FF8A7A"), New: lipgloss.Color("#F3C969"),
}
var light = palette{
	Accent: lipgloss.Color("#0F766E"), Fg: lipgloss.Color("#13201E"), Muted: lipgloss.Color("#5B6B69"),
	Faint: lipgloss.Color("#9AABA8"), Border: lipgloss.Color("#D5E0DD"), Sel: lipgloss.Color("#EAF2F0"),
	OK: lipgloss.Color("#2F7D32"), Err: lipgloss.Color("#C2362B"), New: lipgloss.Color("#A16207"),
}

type styles struct {
	p                                  palette
	Accent, Fg, Muted, Faint, Bold, OK lipgloss.Style
	Err, New, Sel, Box                 lipgloss.Style
}

func newStyles(p palette) styles {
	n := lipgloss.NewStyle
	return styles{p: p,
		Accent: n().Foreground(p.Accent), Fg: n().Foreground(p.Fg), Muted: n().Foreground(p.Muted),
		Faint: n().Foreground(p.Faint), Bold: n().Foreground(p.Fg).Bold(true), OK: n().Foreground(p.OK),
		Err: n().Foreground(p.Err), New: n().Foreground(p.New), Sel: n().Background(p.Sel),
		Box: n().Border(lipgloss.RoundedBorder()).BorderForeground(p.Border).Padding(0, 1),
	}
}

func (s styles) help(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, s.Fg.Render(pairs[i])+" "+s.Faint.Render(pairs[i+1]))
	}
	return strings.Join(parts, s.Faint.Render("  ·  "))
}
