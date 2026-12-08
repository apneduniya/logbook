package autostart

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/apneduniya/logbook/internal/agent/install/atomicfile"
)

// Launchd manages the macOS LaunchAgent.
type Launchd struct {
	plistPath string
	logPath   string
	domain    string // gui/<uid>
	run       Runner
	sleep     func(time.Duration)
	// loadedNow is set when Install has just loaded the job, which
	// RunAtLoad then started with the binary just installed.
	loadedNow bool
}

// bootoutWait bounds how long Install waits for launchd to finish removing
// the old job: bootout returns before that, and a bootstrap sent too early
// fails with "Bootstrap failed: 5: Input/output error".
const (
	bootoutPoll  = 250 * time.Millisecond
	bootoutPolls = 20 // 5 s
)

// kickstartTimeout bounds `launchctl kickstart -k`, which returns once the
// job runs again. The old process first gets time to exit, and launchd
// starts a job at most once per ThrottleInterval, so restarting one that
// started less than that ago waits out the rest of it.
const kickstartTimeout = launchdThrottle*time.Second + 30*time.Second

// NewLaunchd returns a Launchd for the user with home directory home and
// numeric id uid. The job's stdout and stderr go to dataDir/launchd.log.
func NewLaunchd(home, dataDir string, uid int, r Runner) *Launchd {
	return &Launchd{
		plistPath: filepath.Join(home, "Library", "LaunchAgents", Label+".plist"),
		logPath:   filepath.Join(dataDir, "launchd.log"),
		domain:    "gui/" + strconv.Itoa(uid),
		run:       r,
		sleep:     time.Sleep,
	}
}

// Path returns the plist path.
func (l *Launchd) Path() string { return l.plistPath }

func (l *Launchd) service() string { return l.domain + "/" + Label }

// Install writes the plist and loads it into the user's GUI domain, which
// also starts the job (RunAtLoad). An unchanged, already loaded job is left
// alone; a changed one is unloaded first, as bootstrap refuses to load a
// label twice.
func (l *Launchd) Install(binPath string) error {
	l.loadedNow = false
	want := LaunchdPlist(binPath, l.logPath)
	have, _, err := atomicfile.ReadOptional(l.plistPath)
	if err != nil {
		return err
	}
	loaded := l.loaded()
	if bytes.Equal(have, want) && loaded {
		return nil
	}
	if err := atomicfile.Write(l.plistPath, want, 0o644); err != nil {
		return fmt.Errorf("writing LaunchAgent: %w", err)
	}
	if loaded {
		if err := run(l.run, "launchctl", "bootout", l.service()); err != nil {
			return fmt.Errorf("unloading old LaunchAgent: %w", err)
		}
		if err := l.waitUnloaded(); err != nil {
			return err
		}
	}
	if err := run(l.run, "launchctl", "bootstrap", l.domain, l.plistPath); err != nil {
		return fmt.Errorf("loading LaunchAgent: %w", err)
	}
	l.loadedNow = true
	return nil
}

// Start makes sure the job runs the binary just installed. A job Install
// has just loaded already does (RunAtLoad), so it is left alone:
// restarting it at once would only make launchd wait out ThrottleInterval
// first. A job that was already loaded, with an unchanged plist, is
// restarted with kickstart -k.
func (l *Launchd) Start() error {
	if l.loadedNow {
		return nil
	}
	if err := runFor(l.run, kickstartTimeout, "launchctl", "kickstart", "-k", l.service()); err != nil {
		return fmt.Errorf("starting LaunchAgent: %w", err)
	}
	return nil
}

// Uninstall stops and unloads the job and deletes the plist.
func (l *Launchd) Uninstall() error {
	if l.loaded() {
		if err := run(l.run, "launchctl", "bootout", l.service()); err != nil {
			return fmt.Errorf("unloading LaunchAgent: %w", err)
		}
	}
	if _, err := atomicfile.RemoveOptional(l.plistPath); err != nil {
		return err
	}
	return nil
}

// Installed reports whether the plist exists.
func (l *Launchd) Installed() (bool, error) {
	_, err := os.Stat(l.plistPath)
	return statExists(err)
}

// waitUnloaded polls until launchd no longer knows the job.
func (l *Launchd) waitUnloaded() error {
	for range bootoutPolls {
		if !l.loaded() {
			return nil
		}
		l.sleep(bootoutPoll)
	}
	return fmt.Errorf("launchd did not unload %s within %s", l.service(), bootoutPoll*bootoutPolls)
}

// loaded reports whether launchd knows the job. "launchctl print" fails for
// an unknown service.
func (l *Launchd) loaded() bool {
	err := run(l.run, "launchctl", "print", l.service())
	return err == nil
}
