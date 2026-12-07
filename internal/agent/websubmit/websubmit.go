package websubmit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/apneduniya/logbook/internal/agent/config"
	"github.com/apneduniya/logbook/internal/agent/crediting"
	"github.com/apneduniya/logbook/internal/agent/devicekey"
	"github.com/apneduniya/logbook/internal/agent/serverapi"
	"github.com/apneduniya/logbook/internal/agent/submit"
	"github.com/apneduniya/logbook/pkg/replay"
)

// PreviewTTL is how long the user has to confirm a preview.
const PreviewTTL = 15 * time.Minute

// maxPreviews bounds the previews kept; a new one replaces the oldest.
const maxPreviews = 8

// The steps a grant allows, as the server names them.
const (
	actionPreview = "preview"
	actionConfirm = "confirm"
)

var (
	// ErrNotSignedIn means the agent has no server or API key.
	ErrNotSignedIn = errors.New("the Logbook agent on this computer isn't signed in; run `logbook login --key <key>`")
	// ErrBusy means another preview or confirm is running.
	ErrBusy = errors.New("the Logbook agent is already preparing a submission; wait for it to finish, then try again")
	// ErrStale means the confirm names no preview the agent still holds
	// for this request: unknown, expired, already confirmed, or made for
	// another project, range or program.
	ErrStale = errors.New("this preview has expired or was already used; preview again")
	// ErrChanged means the part built for the confirm differs from the
	// one previewed.
	ErrChanged = errors.New("what this computer would upload has changed since the preview; preview again")
)

// Request is what the page asks for: a project, a range of UTC days and a
// program's slug ("" for none), as `logbook submit` takes them.
type Request struct {
	Project string `json:"project"`
	From    string `json:"from"`
	To      string `json:"to"`
	Program string `json:"program"`
}

func (r Request) submit() submit.Request {
	return submit.Request{Project: r.Project, From: r.From, To: r.To, Program: r.Program}
}

// Preview is what the page shows before the user confirms.
type Preview struct {
	// ID names this preview in the confirm.
	ID string `json:"preview_id"`
	// Summary lists what the upload holds and reveals, as `logbook
	// submit` prints it.
	Summary string `json:"summary"`
}

// Result is the server's answer to the upload.
type Result struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	// ReviewURL is the review link. It is a credential: the page offers to
	// copy it and never prints it.
	ReviewURL string `json:"review_url,omitempty"`
	// AddCommand is what each of the user's other devices with minutes in
	// the range runs to add its part; "" when there are none.
	AddCommand string `json:"add_command,omitempty"`
}

// Server is the server calls a submission makes. *serverapi.Client
// satisfies it.
type Server interface {
	submit.Server
	RedeemGrant(ctx context.Context, t serverapi.Target, g serverapi.GrantRedemption) error
}

// Log is the local database: the device's registration and the event log
// proofs are built from. *localdb.DB satisfies it.
type Log interface {
	devicekey.Reader
	crediting.LogReader
}

// Options configures a Service.
type Options struct {
	// Settings returns the current config; the server and API key are read
	// for every step, so a new login applies at once.
	Settings func() config.Config
	// Server must allow submit's timeouts (daemon.NewSubmitHTTPClient).
	Server Server
	Log    Log
	Now    func() time.Time
}

// Service runs browser submissions. It is safe for concurrent use.
type Service struct {
	o Options
	// build is submit.Build; tests replace it.
	build func(context.Context, submit.Request, submit.Env) (submit.Draft, error)
	// busy holds a token while a preview or confirm runs.
	busy chan struct{}

	mu       sync.Mutex
	previews map[string]preview
}

// preview is what the agent keeps of a preview: never the body, only its
// digest.
type preview struct {
	req     Request
	digest  [sha256.Size]byte
	expires time.Time
}

// New returns a Service.
func New(o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Service{o: o, build: submit.Build, busy: make(chan struct{}, 1), previews: map[string]preview{}}
}

// Preview redeems grant for previewing req, then builds this device's
// part in memory and returns what it holds and reveals. Nothing is
// uploaded or written.
func (s *Service) Preview(ctx context.Context, grant string, req Request) (Preview, error) {
	done, err := s.begin()
	if err != nil {
		return Preview{}, err
	}
	defer done()
	env, err := s.start(ctx, grant, actionPreview, req)
	if err != nil {
		return Preview{}, err
	}
	d, err := s.build(ctx, req.submit(), env)
	if err != nil {
		return Preview{}, err
	}
	id := newID()
	s.remember(id, preview{req: req, digest: sha256.Sum256(d.Body), expires: s.o.Now().Add(PreviewTTL)})
	return Preview{ID: id, Summary: d.Text()}, nil
}

// Confirm redeems grant for confirming req, then uploads this device's
// part if it is exactly the body that preview previewID showed. The
// preview is used up whatever happens next.
func (s *Service) Confirm(ctx context.Context, grant, previewID string, req Request) (Result, error) {
	done, err := s.begin()
	if err != nil {
		return Result{}, err
	}
	defer done()
	env, err := s.start(ctx, grant, actionConfirm, req)
	if err != nil {
		return Result{}, err
	}
	p, err := s.take(previewID, req)
	if err != nil {
		return Result{}, err
	}
	d, err := s.build(ctx, req.submit(), env)
	if err != nil {
		return Result{}, err
	}
	if sha256.Sum256(d.Body) != p.digest {
		return Result{}, ErrChanged
	}
	// The user has confirmed: a page closed during the upload doesn't stop
	// it, so a submission is never left half-sent on the agent's side.
	// The upload has its own timeout.
	res, err := d.Upload(context.WithoutCancel(ctx), env)
	if err != nil {
		return Result{}, err
	}
	out := Result{ID: res.ID, Status: res.Status, ReviewURL: res.ReviewURL}
	if len(d.Summary.Others) > 0 {
		out.AddCommand = submit.AddCommand(d.Request, res.ID)
	}
	return out, nil
}

// begin takes the one slot previews and confirms run in.
func (s *Service) begin() (done func(), err error) {
	select {
	case s.busy <- struct{}{}:
		return func() { <-s.busy }, nil
	default:
		return nil, ErrBusy
	}
}

// start redeems grant for action on req, before anything else happens,
// and returns what package submit works with.
func (s *Service) start(ctx context.Context, grant, action string, req Request) (submit.Env, error) {
	cfg := s.o.Settings()
	server := strings.TrimRight(cfg.ServerURL, "/")
	if cfg.APIKey == "" || server == "" {
		return submit.Env{}, ErrNotSignedIn
	}
	target := serverapi.Target{BaseURL: server, APIKey: cfg.APIKey}
	if err := s.o.Server.RedeemGrant(ctx, target, serverapi.GrantRedemption{
		Grant: grant, Action: action, Project: req.Project, From: req.From, To: req.To, Program: req.Program,
	}); err != nil {
		return submit.Env{}, err
	}
	device, err := devicekey.Registered(ctx, s.o.Log, server)
	if errors.Is(err, devicekey.ErrNotRegistered) {
		return submit.Env{}, fmt.Errorf("%w; leave the agent running for a minute, then try again", err)
	}
	if err != nil {
		return submit.Env{}, err
	}
	return submit.Env{
		Server: s.o.Server, Target: target, DeviceID: device, Now: s.o.Now,
		Prove: func(ctx context.Context, keys []replay.Key) (crediting.Proofs, error) {
			return crediting.BuildProofs(ctx, s.o.Log, device, keys)
		},
	}, nil
}

// remember keeps a preview, dropping expired ones and, past maxPreviews,
// the oldest.
func (s *Service) remember(id string, p preview) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.o.Now()
	oldest := ""
	for k, v := range s.previews {
		if !now.Before(v.expires) {
			delete(s.previews, k)
			continue
		}
		if oldest == "" || v.expires.Before(s.previews[oldest].expires) {
			oldest = k
		}
	}
	if len(s.previews) >= maxPreviews {
		delete(s.previews, oldest)
	}
	s.previews[id] = p
}

// take removes and returns the unexpired preview id made for req.
func (s *Service) take(id string, req Request) (preview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.previews[id]
	if !ok || p.req != req {
		return preview{}, ErrStale
	}
	delete(s.previews, id)
	if !s.o.Now().Before(p.expires) {
		return preview{}, ErrStale
	}
	return p, nil
}

// newID returns a random preview id.
func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error
	return hex.EncodeToString(b)
}
