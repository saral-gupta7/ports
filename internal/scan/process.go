package scan

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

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
