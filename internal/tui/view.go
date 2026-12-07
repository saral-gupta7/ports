package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/saral-gupta7/ports/internal/scan"
)

func pad(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		if n <= 1 {
			return string(r[:n])
		}
		return string(r[:n-1]) + "…"
	}
	return s + strings.Repeat(" ", n-len(r))
}

func padL(s string, n int) string {
	if len([]rune(s)) >= n {
		return s
	}
	return strings.Repeat(" ", n-len([]rune(s))) + s
}

func (m *Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.WindowTitle = "ports"
	if m.w == 0 {
		return v
	}
	st := m.st
	w := min(m.w-4, 100)

	dot := st.Accent.Render("●")
	if m.pulse%2 == 1 {
		dot = st.Faint.Render("●")
	}
	list := m.visible()
	left := dot + " " + st.Bold.Render("ports")
	count := fmt.Sprintf("%d listening", len(m.list))
	if m.filter != "" {
		count = fmt.Sprintf("%d of %d", len(list), len(m.list))
	}
	right := st.Muted.Render(count) + st.Faint.Render(" · live")
	header := left + strings.Repeat(" ", max(2, w-lipgloss.Width(left)-lipgloss.Width(right))) + right

	cPort, cPid, cAge, cReach := 8, 7, 4, 10
	cWhat := max(12, (w-cPort-cPid-cAge-cReach-8)*55/100)
	cProj := max(8, w-cPort-cPid-cAge-cReach-cWhat-8)
	head := st.Faint.Render("  " + padL("PORT", cPort-2) + "  " + pad("WHAT", cWhat) + "  " + pad("PROJECT", cProj) + "  " + padL("PID", cPid) + "  " + padL("UP", cAge) + "  " + pad("REACH", cReach))

	var rows []string
	var group scan.Group = -1
	selRow := 0
	for i, l := range list {
		if l.Group != group {
			group = l.Group
			if len(rows) > 0 {
				rows = append(rows, "")
			}
			rows = append(rows, st.Accent.Render(strings.ToUpper(group.String())))
		}
		label := l.Label()
		proj := l.Project
		if proj == "" {
			proj = "—"
		}
		mark := "  "
		if t, ok := m.firstAt[key(l)]; ok && !t.IsZero() && time.Since(t) < 20*time.Second {
			mark = st.New.Render("+ ")
		}
		reach := st.Faint.Render(pad(l.Where(), cReach))
		if l.Public {
			reach = st.New.Render(pad(l.Where(), cReach))
		}
		portS := padL(":"+strconv.Itoa(int(l.Port)), cPort-2)
		line := ""
		if i == m.cursor {
			selRow = len(rows)
			line = st.Accent.Render("▸ ") + st.Bold.Render(portS) + "  " + st.Bold.Render(pad(label, cWhat)) + "  " +
				st.Fg.Render(pad(proj, cProj)) + "  " + st.Muted.Render(padL(strconv.Itoa(int(l.PID)), cPid)) + "  " +
				st.Muted.Render(padL(l.Age(), cAge)) + "  " + reach
		} else {
			fg := st.Fg
			if l.Group == scan.System {
				fg = st.Muted
			}
			line = mark + fg.Render(portS) + "  " + fg.Render(pad(label, cWhat)) + "  " + st.Muted.Render(pad(proj, cProj)) + "  " +
				st.Faint.Render(padL(strconv.Itoa(int(l.PID)), cPid)) + "  " + st.Faint.Render(padL(l.Age(), cAge)) + "  " + reach
		}
		rows = append(rows, line)
	}
	switch {
	case m.err != nil:
		rows = []string{st.Err.Render(m.err.Error())}
	case m.scanned.IsZero():
		rows = []string{st.Faint.Render("listening for ports…")}
	case len(list) == 0 && m.filter != "":
		rows = []string{st.Faint.Render("nothing matches “" + m.filter + "” · esc to clear")}
	case len(list) == 0:
		rows = []string{st.Faint.Render("nothing is listening. quiet harbour.")}
	}

	detail := ""
	if l, ok := m.current(); ok {
		cmd := l.Cmdline
		if cmd == "" {
			cmd = l.Name
		}
		lines := []string{
			st.Faint.Render("url     ") + st.Accent.Render(l.URL()) + st.Faint.Render("   addr ") + st.Muted.Render(strings.Join(l.Addrs, ", ")),
			st.Faint.Render("command ") + st.Fg.Render(pad(cmd, w-14)),
		}
		if l.Cwd != "" && l.Cwd != "/" {
			lines = append(lines, st.Faint.Render("folder  ")+st.Muted.Render(pad(tildify(l.Cwd), w-14)))
		}
		if !l.Started.IsZero() {
			lines = append(lines, st.Faint.Render("since   ")+st.Muted.Render(l.Started.Format("Mon 15:04"))+st.Faint.Render("   user ")+st.Muted.Render(l.User))
		}
		detail = st.Box.Width(w).Render(strings.Join(lines, "\n"))
	}

	footer := st.help("↑↓", "move", "enter", "open", "x", "stop", "c", "copy url", "/", "filter", "q", "quit")
	switch {
	case m.confirm != nil:
		verb := "stop"
		if m.force {
			verb = "force-stop"
		}
		footer = st.Err.Render("● ") + st.Fg.Render(fmt.Sprintf("%s %s on :%d (pid %d)?  ", verb, m.confirm.Label(), m.confirm.Port, m.confirm.PID)) + st.help("y", "yes", "any key", "no")
	case m.typing:
		footer = st.Accent.Render("/ ") + st.Fg.Render(m.filter) + st.Accent.Render("▏") + st.Faint.Render("   enter keep · esc clear")
	case m.toast != "":
		c := st.Accent
		if m.toastErr {
			c = st.Err
		}
		footer = c.Render("● ") + st.Fg.Render(m.toast)
	case m.filter != "":
		footer = st.Faint.Render("filter ") + st.Accent.Render(m.filter) + st.Faint.Render("  ·  esc clears  ·  ") + footer
	}

	room := m.h - 2 - 2 - 2 - lipgloss.Height(detail) - 3
	if room < 3 {
		room = 3
	}
	if selRow < m.offset {
		m.offset = selRow
	}
	if selRow >= m.offset+room {
		m.offset = selRow - room + 1
	}
	if m.offset > max(0, len(rows)-room) {
		m.offset = max(0, len(rows)-room)
	}
	shown := rows[m.offset:min(len(rows), m.offset+room)]
	body := head + "\n" + strings.Join(shown, "\n")
	page := header + "\n\n" + body
	gap := m.h - lipgloss.Height(page) - lipgloss.Height(detail) - 5
	if gap < 1 {
		gap = 1
	}
	if detail != "" {
		page += strings.Repeat("\n", gap) + detail
	} else {
		page += strings.Repeat("\n", gap+1)
	}
	page += "\n\n" + footer
	v.Content = lipgloss.NewStyle().Padding(1, 2).Render(page)
	return v
}

func tildify(p string) string {
	if h, err := userHome(); err == nil && strings.HasPrefix(p, h) {
		return "~" + strings.TrimPrefix(p, h)
	}
	return p
}

func userHome() (string, error) { return os.UserHomeDir() }
