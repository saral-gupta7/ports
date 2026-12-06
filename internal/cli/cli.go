// Package cli wires ports' commands together.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/saral-gupta7/ports/internal/scan"
	"github.com/saral-gupta7/ports/internal/tui"
)

var (
	accent = lipgloss.NewStyle().Foreground(lipgloss.Color("#6FD3C4"))
	muted  = lipgloss.NewStyle().Foreground(lipgloss.Color("#8FA09E"))
	faint  = lipgloss.NewStyle().Foreground(lipgloss.Color("#566664"))
	bold   = lipgloss.NewStyle().Bold(true)
	okS    = lipgloss.NewStyle().Foreground(lipgloss.Color("#8FD6A0"))
	warn   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F3C969"))
)

func interactive() bool { return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd()) }

func parsePort(s string) (uint32, error) {
	n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(s), ":"))
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("%q isn't a port (1–65535)", s)
	}
	return uint32(n), nil
}

// NewRoot builds the command tree.
func NewRoot(version string) *cobra.Command {
	var asJSON, all bool
	root := &cobra.Command{
		Use:   "ports [port]",
		Short: "What's on :3000?",
		Long: "ports shows every listening port on this machine, which project and\n" +
			"process own it, and lets you open or stop it. Run it bare for the live UI.",
		Example: "  ports                  # the live UI\n" +
			"  ports 3000             # who's on 3000?\n" +
			"  ports kill 3000        # stop whatever holds 3000\n" +
			"  ports list --json      # for scripts",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				p, err := parsePort(args[0])
				if err != nil {
					return err
				}
				return who(cmd.Context(), p, asJSON)
			}
			if !interactive() || asJSON {
				return list(cmd.Context(), asJSON, all)
			}
			return tui.Run(cmd.Context(), tui.Options{Version: version})
		},
	}
	root.Flags().BoolVar(&asJSON, "json", false, "print JSON instead of the UI")
	root.Flags().BoolVarP(&all, "all", "a", false, "include apps & system in plain output")

	listCmd := &cobra.Command{
		Use: "list", Short: "print listening ports as a table",
		RunE: func(cmd *cobra.Command, args []string) error { return list(cmd.Context(), asJSON, all) },
	}
	listCmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	listCmd.Flags().BoolVarP(&all, "all", "a", false, "include apps & system")

	var force bool
	killCmd := &cobra.Command{
		Use: "kill <port>", Short: "stop whatever is listening on a port", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := parsePort(args[0])
			if err != nil {
				return err
			}
			ls, err := scan.Find(cmd.Context(), p)
			if err != nil {
				return err
			}
			if len(ls) == 0 {
				fmt.Fprintln(os.Stderr, faint.Render(fmt.Sprintf(":%d is already free", p)))
				return nil
			}
			for _, l := range ls {
				if err := scan.Stop(cmd.Context(), l.PID, force); err != nil {
					return err
				}
				if scan.WaitGone(cmd.Context(), l.PID, 3*time.Second) {
					fmt.Fprintln(os.Stderr, okS.Render("✓ ")+fmt.Sprintf("stopped %s (pid %d) · :%d is free", bold.Render(l.Label()), l.PID, p))
				} else {
					return fmt.Errorf("%s (pid %d) is still running; try ports kill %d --force", l.Label(), l.PID, p)
				}
			}
			return nil
		},
	}
	killCmd.Flags().BoolVarP(&force, "force", "f", false, "SIGKILL instead of asking nicely")

	openCmd := &cobra.Command{
		Use: "open <port>", Short: "open http://localhost:<port> in the browser", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := parsePort(args[0])
			if err != nil {
				return err
			}
			u := fmt.Sprintf("http://localhost:%d", p)
			var c *exec.Cmd
			switch runtime.GOOS {
			case "darwin":
				c = exec.Command("open", u)
			case "windows":
				c = exec.Command("cmd", "/c", "start", "", u)
			default:
				c = exec.Command("xdg-open", u)
			}
			return c.Start()
		},
	}
	root.AddCommand(listCmd, killCmd, openCmd)
	return root
}

func who(ctx context.Context, port uint32, asJSON bool) error {
	ls, err := scan.Find(ctx, port)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(ls)
	}
	if len(ls) == 0 {
		fmt.Println(okS.Render("○ ") + fmt.Sprintf(":%d is free", port))
		return nil
	}
	for _, l := range ls {
		fmt.Println(accent.Render("● ") + bold.Render(fmt.Sprintf(":%d", l.Port)) + "  " + bold.Render(l.Label()) + faint.Render(fmt.Sprintf("  pid %d · up %s · %s", l.PID, l.Age(), l.Where())))
		if l.Project != "" {
			fmt.Println(faint.Render("  project ") + l.Project + faint.Render("  "+l.Cwd))
		}
		fmt.Println(faint.Render("  command ") + muted.Render(l.Cmdline))
		fmt.Println(faint.Render("  stop it ") + accent.Render(fmt.Sprintf("ports kill %d", l.Port)))
	}
	return nil
}

func list(ctx context.Context, asJSON, all bool) error {
	ls, err := scan.Scan(ctx)
	if err != nil {
		return err
	}
	if !all {
		var keep []scan.Listener
		for _, l := range ls {
			if l.Group != scan.System {
				keep = append(keep, l)
			}
		}
		ls = keep
	}
	if asJSON {
		if ls == nil {
			ls = []scan.Listener{}
		}
		return json.NewEncoder(os.Stdout).Encode(ls)
	}
	if len(ls) == 0 {
		fmt.Println(faint.Render("nothing is listening" + map[bool]string{true: "", false: " (use --all to include apps & system)"}[all]))
		return nil
	}
	for _, l := range ls {
		reach := faint.Render(l.Where())
		if l.Public {
			reach = warn.Render(l.Where())
		}
		proj := l.Project
		if proj == "" {
			proj = "—"
		}
		fmt.Printf("%s  %s  %s  %s  %s\n", accent.Render(fmt.Sprintf("%6s", ":"+strconv.Itoa(int(l.Port)))),
			bold.Render(fmt.Sprintf("%-22s", trunc(l.Label(), 22))), fmt.Sprintf("%-18s", trunc(proj, 18)),
			faint.Render(fmt.Sprintf("pid %-7d up %-4s", l.PID, l.Age())), reach)
	}
	return nil
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

var _ = errors.New
