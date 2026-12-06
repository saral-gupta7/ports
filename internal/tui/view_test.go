package tui

import (
	"context"
	"os"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/saral-gupta7/ports/internal/scan"
)

// TestView renders the live view from a real scan. PORTS_SHOT=file dumps it.
func TestView(t *testing.T) {
	m := New(context.Background(), Options{})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	list, err := scan.Scan(context.Background())
	if err != nil {
		t.Skip("can't scan here:", err)
	}
	m.Update(scanMsg{list: list})
	m.firstAt["x"] = time.Now()
	v := m.View().Content
	if v == "" {
		t.Fatal("empty view")
	}
	if p := os.Getenv("PORTS_SHOT"); p != "" {
		os.WriteFile(p, []byte(v), 0o644)
	}
}
