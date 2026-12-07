package scan

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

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
	procs := map[int32]*Listener{}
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
