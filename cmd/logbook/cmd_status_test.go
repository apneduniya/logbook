package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/apneduniya/logbook/internal/agent/config"
	"github.com/apneduniya/logbook/internal/agent/crediting"
	"github.com/apneduniya/logbook/internal/agent/devicekey"
	"github.com/apneduniya/logbook/internal/agent/status"
	"github.com/apneduniya/logbook/pkg/evidence"
)

func TestPrintCreditingShowsClockProblem(t *testing.T) {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	printCrediting(p, crediting.Status{Minutes: crediting.MinutesStatus{Clock: "the system clock is behind the last sealed day"}})
	if !strings.Contains(b.String(), "clock: the system clock is behind the last sealed day") {
		t.Fatalf("output:\n%s", b.String())
	}
}

// status prints the device key's fingerprint, which an auditor compares
// with the keys in a verification bundle (`logbook verify --key`).
func TestStatusShowsKeyFingerprint(t *testing.T) {
	dir := t.TempDir()
	if got := keyFingerprint(dir); got != "" {
		t.Fatalf("fingerprint without a key = %q", got)
	}
	k, err := devicekey.Create(config.DeviceKeyPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	want := evidence.KeyFingerprint(k.Public())
	if got := keyFingerprint(dir); got != want || len(got) != 16 {
		t.Fatalf("fingerprint = %q, want %q", got, want)
	}
	var b strings.Builder
	printStatus(&b, status.Snapshot{}, "127.0.0.1:1", want)
	if !strings.Contains(b.String(), "Key:        "+want) {
		t.Fatalf("output:\n%s", b.String())
	}
}

// status prints the agent's version, and whether the running agent takes
// submissions from the website (the web app reads the same capability).
func TestStatusShowsVersionAndCapabilities(t *testing.T) {
	for _, tt := range []struct {
		snap status.Snapshot
		want string
	}{
		{status.Snapshot{Version: "v0.3.0", DaemonRunning: true, Capabilities: []string{"browser_submit"}},
			"Version:    v0.3.0 (can submit hours from the Logbook website)\n"},
		// The project page sends people here when it can't reach the agent.
		{status.Snapshot{Version: "v0.3.0", DaemonRunning: true, Capabilities: []string{},
			BrowserSubmitProblem: "it listens on 127.0.0.1:47300, and the website calls only 127.0.0.1:47231"},
			"Version:    v0.3.0 (can't submit hours from the Logbook website: it listens on 127.0.0.1:47300, and the website calls only 127.0.0.1:47231)\n"},
		{status.Snapshot{Version: "v0.3.0", Capabilities: []string{}}, "Version:    v0.3.0\n"},
	} {
		var b strings.Builder
		printStatus(&b, tt.snap, "127.0.0.1:1", "")
		if !strings.Contains(b.String(), tt.want) {
			t.Errorf("output:\n%s\nwant %q", b.String(), tt.want)
		}
	}
}
