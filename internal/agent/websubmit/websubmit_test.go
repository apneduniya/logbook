package websubmit

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/apneduniya/logbook/internal/agent/config"
	"github.com/apneduniya/logbook/internal/agent/devicekey"
	"github.com/apneduniya/logbook/internal/agent/localdb"
	"github.com/apneduniya/logbook/internal/agent/serverapi"
	"github.com/apneduniya/logbook/internal/agent/submit"
	"github.com/apneduniya/logbook/pkg/submission"
)

const (
	server  = "https://api.logbook.example"
	laptop  = "a0000000-0000-4000-8000-000000000001"
	desktop = "b0000000-0000-4000-8000-000000000002"
	grant   = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

var now = time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)

// fakeServer redeems grants and answers the plan and uploads.
type fakeServer struct {
	mu        sync.Mutex
	redeemErr error
	redeemed  []serverapi.GrantRedemption
	plan      submission.Plan
	plans     int
	// planGate, when set, holds the plan call until it is closed.
	planGate  chan struct{}
	submitted [][]byte
}

func (f *fakeServer) RedeemGrant(_ context.Context, t serverapi.Target, g serverapi.GrantRedemption) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t.BaseURL != server || t.APIKey != "k" {
		return errors.New("wrong target")
	}
	f.redeemed = append(f.redeemed, g)
	return f.redeemErr
}

func (f *fakeServer) Plan(context.Context, serverapi.Target, serverapi.PlanQuery) (submission.Plan, error) {
	f.mu.Lock()
	f.plans++
	gate, plan := f.planGate, f.plan
	f.mu.Unlock()
	if gate != nil {
		<-gate
	}
	return plan, nil
}

func (f *fakeServer) Submit(_ context.Context, _ serverapi.Target, body []byte) (serverapi.Submitted, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.submitted = append(f.submitted, body)
	return serverapi.Submitted{ID: "c0000000-0000-4000-8000-000000000003", Status: "verifying",
		ReviewURL: "https://logbook.example/r/secret-token"}, nil
}

func (f *fakeServer) AddPart(context.Context, serverapi.Target, string, []byte) (serverapi.Submitted, error) {
	return serverapi.Submitted{}, errors.New("a browser submission never adds a part")
}

// fakeLog is the device's registration. Proofs are never built: the
// plans here hold no minute a part could list.
type fakeLog map[string]string

func (l fakeLog) Prefix(context.Context, string) (map[string]string, error) { return l, nil }

func (l fakeLog) View(context.Context, func(*localdb.Snapshot) error) error {
	return errors.New("no proofs in these tests")
}

// plan is the server's plan for app on 20 Nov: one minute of this device,
// stored before minutes had keys, so the part lists none (the body is
// still a valid upload); other adds a minute of the desktop.
func plan(other bool) submission.Plan {
	sealed := "2026-11-24"
	p := submission.Plan{Project: "app", From: "2026-11-20", To: "2026-11-20",
		Devices: []submission.PlanDevice{{ID: laptop, Name: "laptop", SealedThrough: &sealed, ThisDevice: true}}}
	row := func(dev string) submission.Minute {
		return submission.Minute{DeviceID: dev, Minute: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC), Project: "app",
			Label: "you", Credited: 60, Cuts: []string{}, Flags: []string{}, RulesVersion: "v1"}
	}
	p.Minutes = append(p.Minutes, row(laptop))
	if other {
		p.Devices = append(p.Devices, submission.PlanDevice{ID: desktop, Name: "desktop", SealedThrough: &sealed})
		p.Minutes = append(p.Minutes, row(desktop))
	}
	return p
}

type fixture struct {
	srv   *fakeServer
	cfg   config.Config
	log   fakeLog
	clock time.Time
	s     *Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{srv: &fakeServer{plan: plan(false)}, clock: now,
		cfg: config.Config{ServerURL: server + "/", APIKey: "k"},
		log: fakeLog{devicekey.KeyID: laptop, devicekey.KeyServer: server}}
	f.s = New(Options{Settings: func() config.Config { return f.cfg }, Server: f.srv, Log: f.log,
		Now: func() time.Time { return f.clock }})
	return f
}

var req = Request{Project: "app", From: "2026-11-20", To: "2026-11-20", Program: "terra"}

// A preview redeems its grant first, then shows the summary; the confirm
// redeems its own grant and uploads exactly the previewed body, with the
// review link and the other devices' command in the answer.
func TestPreviewThenConfirm(t *testing.T) {
	f := newFixture(t)
	f.srv.plan = plan(true)
	p, err := f.s.Preview(context.Background(), grant, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.ID) != 32 || !strings.Contains(p.Summary, "Submitting app, 2026-11-20 to 2026-11-20, to program terra.") {
		t.Fatalf("preview = %+v", p)
	}
	if len(f.srv.submitted) != 0 {
		t.Fatal("the preview uploaded")
	}
	res, err := f.s.Confirm(context.Background(), grant, p.ID, req)
	if err != nil {
		t.Fatal(err)
	}
	want := serverapi.GrantRedemption{Grant: grant, Action: "preview", Project: "app", From: "2026-11-20", To: "2026-11-20", Program: "terra"}
	if len(f.srv.redeemed) != 2 || f.srv.redeemed[0] != want {
		t.Fatalf("redeemed %+v", f.srv.redeemed)
	}
	if want.Action = "confirm"; f.srv.redeemed[1] != want {
		t.Fatalf("confirm redeemed %+v", f.srv.redeemed[1])
	}
	built, err := submit.Build(context.Background(), req.submit(), submit.Env{Server: f.srv, Target: serverapi.Target{BaseURL: server}, DeviceID: laptop,
		Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.srv.submitted) != 1 || string(f.srv.submitted[0]) != string(built.Body) {
		t.Fatalf("uploaded %d bodies, want the previewed one", len(f.srv.submitted))
	}
	if res.ID == "" || res.Status != "verifying" || res.ReviewURL != "https://logbook.example/r/secret-token" ||
		res.AddCommand != "logbook submit app --from 2026-11-20 --to 2026-11-20 --add "+res.ID {
		t.Fatalf("result = %+v", res)
	}
}

// A refused grant stops everything before the agent reads its log or asks
// for the plan.
func TestRefusedGrantDoesNothing(t *testing.T) {
	f := newFixture(t)
	f.srv.redeemErr = serverapi.ErrGrantRefused
	if _, err := f.s.Preview(context.Background(), grant, req); !errors.Is(err, serverapi.ErrGrantRefused) {
		t.Fatalf("Preview = %v", err)
	}
	if _, err := f.s.Confirm(context.Background(), grant, "any", req); !errors.Is(err, serverapi.ErrGrantRefused) {
		t.Fatalf("Confirm = %v", err)
	}
	if f.srv.plans != 0 || len(f.srv.submitted) != 0 || len(f.s.previews) != 0 {
		t.Fatalf("%d plans, %d uploads, %d previews after a refused grant", f.srv.plans, len(f.srv.submitted), len(f.s.previews))
	}
}

// A confirm needs a preview it hasn't used, made for the same request, in
// the last PreviewTTL.
func TestConfirmNeedsItsPreview(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, f *fixture, id string) (string, Request)
	}{
		{"no preview", func(*testing.T, *fixture, string) (string, Request) { return "0123456789abcdef0123456789abcdef", req }},
		{"another program", func(_ *testing.T, _ *fixture, id string) (string, Request) {
			r := req
			r.Program = ""
			return id, r
		}},
		{"other days", func(_ *testing.T, _ *fixture, id string) (string, Request) {
			r := req
			r.From = "2026-11-19"
			return id, r
		}},
		{"expired", func(_ *testing.T, f *fixture, id string) (string, Request) {
			f.clock = f.clock.Add(PreviewTTL)
			return id, req
		}},
		{"already confirmed", func(t *testing.T, f *fixture, id string) (string, Request) {
			if _, err := f.s.Confirm(context.Background(), grant, id, req); err != nil {
				t.Fatal(err)
			}
			f.srv.submitted = nil
			return id, req
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			p, err := f.s.Preview(context.Background(), grant, req)
			if err != nil {
				t.Fatal(err)
			}
			id, r := tt.setup(t, f, p.ID)
			if _, err := f.s.Confirm(context.Background(), grant, id, r); !errors.Is(err, ErrStale) {
				t.Fatalf("Confirm = %v, want ErrStale", err)
			}
			if len(f.srv.submitted) != 0 {
				t.Fatal("uploaded without its preview")
			}
		})
	}
}

// When what would be uploaded changed since the preview, nothing is
// uploaded and the user previews again.
func TestConfirmRefusesAChangedBody(t *testing.T) {
	f := newFixture(t)
	bodies := []string{`{"a":1}`, `{"a":2}`}
	f.s.build = func(_ context.Context, r submit.Request, _ submit.Env) (submit.Draft, error) {
		b := bodies[0]
		bodies = bodies[1:]
		return submit.Draft{Request: r, Body: []byte(b)}, nil
	}
	p, err := f.s.Preview(context.Background(), grant, req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Confirm(context.Background(), grant, p.ID, req); !errors.Is(err, ErrChanged) {
		t.Fatalf("Confirm = %v, want ErrChanged", err)
	}
	if len(f.srv.submitted) != 0 {
		t.Fatal("a changed body was uploaded")
	}
	if _, err := f.s.Confirm(context.Background(), grant, p.ID, req); !errors.Is(err, ErrStale) {
		t.Fatalf("second Confirm = %v, want ErrStale", err)
	}
}

// One preview or confirm runs at a time; a second is refused at once,
// without spending its grant.
func TestOneAtATime(t *testing.T) {
	f := newFixture(t)
	f.srv.planGate = make(chan struct{})
	errc := make(chan error, 1)
	go func() {
		_, err := f.s.Preview(context.Background(), grant, req)
		errc <- err
	}()
	for {
		f.srv.mu.Lock()
		started := f.srv.plans == 1
		f.srv.mu.Unlock()
		if started {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := f.s.Preview(context.Background(), grant, req); !errors.Is(err, ErrBusy) {
		t.Fatalf("second Preview = %v, want ErrBusy", err)
	}
	close(f.srv.planGate)
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
	if len(f.srv.redeemed) != 1 {
		t.Fatalf("redeemed %d grants, want only the first", len(f.srv.redeemed))
	}
}

func TestNeedsSignInAndRegistration(t *testing.T) {
	f := newFixture(t)
	f.cfg.APIKey = ""
	if _, err := f.s.Preview(context.Background(), grant, req); !errors.Is(err, ErrNotSignedIn) || len(f.srv.redeemed) != 0 {
		t.Fatalf("signed out: %v, %d redeemed", err, len(f.srv.redeemed))
	}
	f.cfg.APIKey = "k"
	f.log[devicekey.KeyServer] = "https://old.example"
	_, err := f.s.Preview(context.Background(), grant, req)
	if !errors.Is(err, devicekey.ErrNotRegistered) || !strings.Contains(err.Error(), "leave the agent running") || f.srv.plans != 0 {
		t.Fatalf("registered elsewhere: %v, %d plans", err, f.srv.plans)
	}
}

// Previews beyond maxPreviews push out the oldest.
func TestPreviewsAreBounded(t *testing.T) {
	f := newFixture(t)
	var ids []string
	for range maxPreviews + 1 {
		p, err := f.s.Preview(context.Background(), grant, req)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
		f.clock = f.clock.Add(time.Second)
	}
	if len(f.s.previews) != maxPreviews {
		t.Fatalf("%d previews kept, want %d", len(f.s.previews), maxPreviews)
	}
	if _, ok := f.s.previews[ids[0]]; ok {
		t.Fatal("the oldest preview was kept")
	}
}
