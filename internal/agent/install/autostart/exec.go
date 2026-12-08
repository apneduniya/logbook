package autostart

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// commandTimeout bounds every launchctl, systemctl, pkill and taskkill
// call, except `launchctl kickstart -k` (kickstartTimeout).
const commandTimeout = 15 * time.Second

// Runner runs a command and returns its combined output.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// Spawner starts binPath with args as a detached background process that
// outlives the installer, without a console window.
type Spawner interface {
	Spawn(binPath string, args ...string) error
}

// ExecRunner runs real commands, each with a timeout.
type ExecRunner struct{}

// Run implements Runner. The command is stopped at ctx's deadline, or
// after commandTimeout when ctx has none.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := withDefaultTimeout(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // callers in this package pass fixed program names (launchctl, systemctl, pkill, taskkill)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// withDefaultTimeout adds commandTimeout to a ctx without a deadline. A
// deadline the caller set is kept, even when it is longer.
func withDefaultTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, commandTimeout)
}

// run calls r with commandTimeout.
func run(r Runner, name string, args ...string) error {
	return runFor(r, commandTimeout, name, args...)
}

// runFor calls r with a fresh context that ends after timeout. The public
// interface has no ctx (the install command's contract), so the timeout
// lives here. The output is already part of the error when the command
// fails.
func runFor(r Runner, timeout time.Duration, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := r.Run(ctx, name, args...)
	return err
}

// exitCoder is satisfied by *exec.ExitError (and test fakes).
type exitCoder interface{ ExitCode() int }

// exitCode returns the process exit code inside err, or -1.
func exitCode(err error) int {
	var ec exitCoder
	if errors.As(err, &ec) {
		return ec.ExitCode()
	}
	return -1
}
