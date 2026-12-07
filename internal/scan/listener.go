package scan

import (
	"fmt"
	"time"
)

type Group int

const (
	Project Group = iota
	Service
	System
)

func (g Group) String() string {
	return [...]string{"your projects", "services", "apps & system"}[g]
}

type Listener struct {
	Port    uint32    `json:"port"`
	Addrs   []string  `json:"addresses"`
	PID     int32     `json:"pid"`
	Name    string    `json:"process"`
	Kind    string    `json:"kind"`
	Project string    `json:"project,omitempty"`
	Cwd     string    `json:"cwd,omitempty"`
	Cmdline string    `json:"command"`
	User    string    `json:"user,omitempty"`
	Started time.Time `json:"started"`
	Group   Group     `json:"-"`
	Public  bool      `json:"public"` // reachable from other machines (not loopback-only)
}

func (l Listener) Label() string {
	if l.Kind != "" {
		return l.Kind
	}
	return l.Name
}

func (l Listener) URL() string { return fmt.Sprintf("http://localhost:%d", l.Port) }

func (l Listener) Where() string {
	if l.Public {
		return "network"
	}
	return "local only"
}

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
