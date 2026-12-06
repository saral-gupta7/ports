// Package tui is ports' live interactive view.
package tui

import (
	"context"
	"fmt"
	"image/color"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"

	"github.com/saral-gupta7/ports/internal/scan"
)

// ---- theme -----------------------------------------------------------------------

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
	p                                     palette
	Accent, Fg, Muted, Faint, Bold, OK    lipgloss.Style
	Err, New, Sel, Box                    lipgloss.Style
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

// ---- model -----------------------------------------------------------------------

type Options struct {
	Version string
	Port    uint32 // jump to this port if present
}

type scanMsg struct {
	list []scan.Listener
	err  error
}
type tickMsg struct{}
type pulseMsg struct{}
type stoppedMsg struct {
	l    scan.Listener
	err  error
	gone bool
}
type clearToast struct{ id int }

type Model struct {
	ctx      context.Context
	opts     Options
	st       styles
	w, h     int
	list     []scan.Listener
	err      error
	cursor   int
	offset   int
	filter   string
	typing   bool
	firstAt  map[string]time.Time // key → first seen, to mark newcomers
	scanned  time.Time
	confirm  *scan.Listener
	force    bool
	toast    string
	toastErr bool
	toastID  int
	pulse    int
	jumped   bool
}

// Run starts the TUI.
func Run(ctx context.Context, opts Options) error {
	_, err := tea.NewProgram(New(ctx, opts), tea.WithContext(ctx)).Run()
	if err == tea.ErrProgramKilled && ctx.Err() != nil {
		return nil
	}
	return err
}

func New(ctx context.Context, opts Options) *Model {
	return &Model{ctx: ctx, opts: opts, st: newStyles(dark), firstAt: map[string]time.Time{}}
}

func key(l scan.Listener) string { return fmt.Sprintf("%d/%d", l.Port, l.PID) }

func (m *Model) scan() tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		c, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		l, err := scan.Scan(c)
		return scanMsg{l, err}
	}
}

func tick() tea.Cmd  { return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return tickMsg{} }) }
func pulse() tea.Cmd { return tea.Tick(600*time.Millisecond, func(time.Time) tea.Msg { return pulseMsg{} }) }

func (m *Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, m.scan(), tick(), pulse())
}

func (m *Model) flash(s string, isErr bool) tea.Cmd {
	m.toast, m.toastErr = s, isErr
	m.toastID++
	id := m.toastID
	return tea.Tick(3500*time.Millisecond, func(time.Time) tea.Msg { return clearToast{id} })
}

func (m *Model) visible() []scan.Listener {
	if m.filter == "" {
		return m.list
	}
	f := strings.ToLower(m.filter)
	var out []scan.Listener
	for _, l := range m.list {
		hay := strings.ToLower(fmt.Sprintf("%d %s %s %s %s", l.Port, l.Label(), l.Name, l.Project, l.Cmdline))
		if strings.Contains(hay, f) {
			out = append(out, l)
		}
	}
	return out
}

func (m *Model) current() (scan.Listener, bool) {
	v := m.visible()
	if m.cursor >= 0 && m.cursor < len(v) {
		return v[m.cursor], true
	}
	return scan.Listener{}, false
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		if msg.IsDark() {
			m.st = newStyles(dark)
		} else {
			m.st = newStyles(light)
		}
	case tickMsg:
		return m, tea.Batch(m.scan(), tick())
	case pulseMsg:
		m.pulse++
		return m, pulse()
	case clearToast:
		if msg.id == m.toastID {
			m.toast = ""
		}
	case scanMsg:
		m.err = msg.err
		if msg.err != nil {
			return m, nil
		}
		// keep the cursor on the same listener across refreshes
		cur, had := m.current()
		first := m.scanned.IsZero()
		m.list, m.scanned = msg.list, time.Now()
		for _, l := range m.list {
			if _, ok := m.firstAt[key(l)]; !ok {
				if first {
					m.firstAt[key(l)] = time.Time{} // already here when we started: not "new"
				} else {
					m.firstAt[key(l)] = time.Now()
				}
			}
		}
		v := m.visible()
		if !m.jumped && m.opts.Port != 0 {
			m.jumped = true
			for i, l := range v {
				if l.Port == m.opts.Port {
					m.cursor = i
				}
			}
		} else if had {
			for i, l := range v {
				if key(l) == key(cur) {
					m.cursor = i
				}
			}
		}
		if m.cursor >= len(v) {
			m.cursor = max(0, len(v)-1)
		}
	case stoppedMsg:
		if msg.err != nil {
			return m, m.flash(msg.err.Error(), true)
		}
		what := fmt.Sprintf("stopped %s on :%d", msg.l.Label(), msg.l.Port)
		if !msg.gone {
			what = fmt.Sprintf("asked %s to stop · still running, K to force", msg.l.Label())
		}
		return m, tea.Batch(m.flash(what, !msg.gone), m.scan())
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m *Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if m.confirm != nil {
		switch k {
		case "y", "enter":
			l, force := *m.confirm, m.force
			m.confirm = nil
			ctx := m.ctx
			return m, func() tea.Msg {
				err := scan.Stop(ctx, l.PID, force)
				gone := err == nil && scan.WaitGone(ctx, l.PID, 2*time.Second)
				return stoppedMsg{l, err, gone}
			}
		default:
			m.confirm = nil
		}
		return m, nil
	}
	if m.typing {
		switch k {
		case "esc":
			m.typing, m.filter = false, ""
		case "enter":
			m.typing = false
		case "backspace":
			if m.filter != "" {
				m.filter = m.filter[:len(m.filter)-1]
			}
		default:
			if t := msg.Key().Text; t != "" {
				m.filter += t
				m.cursor = 0
			}
		}
		return m, nil
	}
	v := m.visible()
	switch k {
	case "q", "esc":
		if k == "esc" && m.filter != "" {
			m.filter = ""
			return m, nil
		}
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(v)-1 {
			m.cursor++
		}
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = max(0, len(v)-1)
	case "/":
		m.typing = true
	case "r":
		return m, tea.Batch(m.scan(), m.flash("refreshed", false))
	case "enter", "o":
		if l, ok := m.current(); ok {
			openURL(l.URL())
			return m, m.flash("opened "+l.URL(), false)
		}
	case "c":
		if l, ok := m.current(); ok {
			if err := clipboard.WriteAll(l.URL()); err != nil {
				return m, tea.Batch(tea.SetClipboard(l.URL()), m.flash("copied "+l.URL(), false))
			}
			return m, m.flash("copied "+l.URL(), false)
		}
	case "p":
		if l, ok := m.current(); ok {
			_ = clipboard.WriteAll(strconv.Itoa(int(l.PID)))
			return m, m.flash(fmt.Sprintf("copied pid %d", l.PID), false)
		}
	case "x", "s", "K", "X":
		if l, ok := m.current(); ok {
			m.confirm = &l
			m.force = k == "K" || k == "X"
		}
	}
	return m, nil
}

func openURL(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", u)
	case "windows":
		c = exec.Command("cmd", "/c", "start", "", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	_ = c.Start()
}

// ---- view ------------------------------------------------------------------------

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

	// header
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

	// columns: port · what · project · pid · up · reach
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

	// detail of the selected listener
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

	// footer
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

	// fit rows in the space left, keeping the selected row visible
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
