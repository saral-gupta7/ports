package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/saral-gupta7/ports/internal/scan"
)

type Options struct {
	Version string
	Port    uint32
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

func tick() tea.Cmd { return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return tickMsg{} }) }
func pulse() tea.Cmd {
	return tea.Tick(600*time.Millisecond, func(time.Time) tea.Msg { return pulseMsg{} })
}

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
