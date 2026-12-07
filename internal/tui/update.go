package tui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"

	"github.com/saral-gupta7/ports/internal/scan"
)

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
