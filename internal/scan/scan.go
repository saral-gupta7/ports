// Package scan finds listening TCP ports and the processes behind them.
package scan

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// Group says what kind of thing owns a port.
type Group int

const (
	Project Group = iota // something you started in a project folder
	Service              // databases, docker, local services
	System               // apps and the OS
)

func (g Group) String() string {
	return [...]string{"your projects", "services", "apps & system"}[g]
}

// Listener is one process listening on one TCP port.
type Listener struct {
	Port    uint32   `json:"port"`
	Addrs   []string `json:"addresses"`
	PID     int32    `json:"pid"`
	Name    string   `json:"process"`
	Kind    string   `json:"kind"`
	Project string   `json:"project,omitempty"`
	Cwd     string   `json:"cwd,omitempty"`
	Cmdline string   `json:"command"`
	User    string   `json:"user,omitempty"`
	Started time.Time `json:"started"`
	Group   Group    `json:"-"`
	Public  bool     `json:"public"` // reachable from other machines (not loopback-only)
}

// Label is the friendliest name for the listener.
func (l Listener) Label() string {
	if l.Kind != "" {
		return l.Kind
	}
	return l.Name
}

// URL is where a browser would find it.
func (l Listener) URL() string { return fmt.Sprintf("http://localhost:%d", l.Port) }

// Where says who can reach it: "local only" or "network".
func (l Listener) Where() string {
	if l.Public {
		return "network"
	}
	return "local only"
}

// Age is a short uptime like "3m", "2h", "4d".
func (l Listener) Age() string {
	if l.Started.IsZero() {
		return "—"
	}
	d := time.Since(l.Started)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// Scan lists every listening TCP port, one entry per port and process.
func Scan(ctx context.Context) ([]Listener, error) {
	conns, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, fmt.Errorf("can't read ports: %w", err)
	}
	type key struct {
		port uint32
		pid  int32
	}
	byKey := map[key]*Listener{}
	procs := map[int32]*Listener{} // process details, looked up once per pid
	home, _ := os.UserHomeDir()
	for _, c := range conns {
		if c.Status != "LISTEN" || c.Laddr.Port == 0 {
			continue
		}
		k := key{c.Laddr.Port, c.Pid}
		l, ok := byKey[k]
		if !ok {
			base, seen := procs[c.Pid]
			if !seen {
				base = describe(ctx, c.Pid, home)
				procs[c.Pid] = base
			}
			cp := *base
			cp.Port, cp.Addrs = c.Laddr.Port, nil
			l = &cp
			byKey[k] = l
		}
		addr := c.Laddr.IP
		if !contains(l.Addrs, addr) {
			l.Addrs = append(l.Addrs, addr)
		}
		if !isLoopback(addr) {
			l.Public = true
		}
	}
	out := make([]Listener, 0, len(byKey))
	for _, l := range byKey {
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		return out[i].Port < out[j].Port
	})
	return out, nil
}

func describe(ctx context.Context, pid int32, home string) *Listener {
	l := &Listener{PID: pid, Group: System}
	if pid <= 0 {
		l.Name = "?"
		return l
	}
	p, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		l.Name = "?"
		return l
	}
	l.Name, _ = p.NameWithContext(ctx)
	l.Cmdline, _ = p.CmdlineWithContext(ctx)
	l.User, _ = p.UsernameWithContext(ctx)
	l.Cwd, _ = p.CwdWithContext(ctx)
	if ms, err := p.CreateTimeWithContext(ctx); err == nil && ms > 0 {
		l.Started = time.UnixMilli(ms)
	}
	exe, _ := p.ExeWithContext(ctx)
	l.Kind, l.Group = classify(l.Name, l.Cmdline, exe)
	inHome := home != "" && l.Cwd != "" && l.Cwd != home && strings.HasPrefix(l.Cwd, home+string(os.PathSeparator))
	if l.Group != System && inHome && !strings.Contains(l.Cwd, "/Library/") {
		l.Project = projectName(l.Cwd)
	}
	if l.Group == Project && l.Project == "" {
		l.Group = System // a runtime with no project folder is an app's helper (e.g. Raycast's node)
	}
	return l
}

// projectName is the git root's folder name, or the folder's own name.
func projectName(dir string) string {
	d := dir
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return filepath.Base(d)
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return filepath.Base(dir)
}

func isLoopback(ip string) bool {
	return ip == "127.0.0.1" || ip == "::1" || strings.HasPrefix(ip, "127.") || ip == "localhost"
}

func contains(xs []string, x string) bool {
	for _, s := range xs {
		if s == x {
			return true
		}
	}
	return false
}

// Find returns the listeners on a port.
func Find(ctx context.Context, port uint32) ([]Listener, error) {
	all, err := Scan(ctx)
	if err != nil {
		return nil, err
	}
	var out []Listener
	for _, l := range all {
		if l.Port == port {
			out = append(out, l)
		}
	}
	return out, nil
}

// Stop asks a process to exit (SIGTERM), or forces it (SIGKILL).
func Stop(ctx context.Context, pid int32, force bool) error {
	p, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		return fmt.Errorf("process %d is already gone", pid)
	}
	if force {
		err = p.KillWithContext(ctx)
	} else {
		err = p.TerminateWithContext(ctx)
	}
	if errors.Is(err, syscall.EPERM) || (err != nil && strings.Contains(err.Error(), "permitted")) {
		return fmt.Errorf("not allowed to stop pid %d (owned by another user; try sudo)", pid)
	}
	return err
}

// WaitGone waits up to d for a process to exit.
func WaitGone(ctx context.Context, pid int32, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if ok, _ := process.PidExistsWithContext(ctx, pid); !ok {
			return true
		}
		time.Sleep(80 * time.Millisecond)
	}
	return false
}
