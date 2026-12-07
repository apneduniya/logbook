package submitgrant

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
	"github.com/apneduniya/logbook/pkg/projectname"
	"github.com/apneduniya/logbook/pkg/submission"
)

// TTL is how long a grant can be redeemed after it is issued.
const TTL = 5 * time.Minute

// Actions a grant allows.
const (
	ActionPreview = "preview"
	ActionConfirm = "confirm"
)

// A token is tokenBytes random bytes in unpadded base64url.
const (
	tokenBytes = 32
	tokenLen   = 43
)

// Limits on a scope's fields, the same as a submission's.
const (
	maxProjectLen = 256
	maxProgramLen = 64
)

var (
	// ErrInvalid wraps every validation failure of a scope; its message is
	// safe to show.
	ErrInvalid = errors.New("invalid submission grant")
	// ErrRefused means the grant is unknown, expired, already redeemed, or
	// for another action or request.
	ErrRefused = errors.New("the submission grant is invalid, expired or already used; start again from the Logbook page")
	// ErrOtherAccount means the grant was issued to another user than the
	// one redeeming it.
	ErrOtherAccount = errors.New("the submission grant is for a different Logbook account than this agent's API key")
)

// Scope is what a grant allows: one action on one exact request.
type Scope struct {
	Action  string
	Project string
	// From and To are the range's first and last UTC days (YYYY-MM-DD).
	From, To string
	// Program is a program's slug, "" for none.
	Program string
}

// ParseScope checks the raw fields of a request and returns its scope,
// with the project name normalised as the agent and server store it.
func ParseScope(action, project, from, to, program string) (Scope, error) {
	if action != ActionPreview && action != ActionConfirm {
		return Scope{}, fmt.Errorf("%w: action must be %q or %q", ErrInvalid, ActionPreview, ActionConfirm)
	}
	project = projectname.Normalize(project)
	if project == "" || len(project) > maxProjectLen {
		return Scope{}, fmt.Errorf("%w: project must be 1-%d bytes", ErrInvalid, maxProjectLen)
	}
	if _, err := submission.ParseRange(from, to); err != nil {
		return Scope{}, fmt.Errorf("%w: %s", ErrInvalid, strings.TrimPrefix(err.Error(), submission.ErrMalformed.Error()+": "))
	}
	if len(program) > maxProgramLen || strings.IndexFunc(program, unicode.IsControl) >= 0 {
		return Scope{}, fmt.Errorf("%w: program must be a program's slug", ErrInvalid)
	}
	return Scope{Action: action, Project: project, From: from, To: to, Program: program}, nil
}

// days returns the scope's range as dates. The scope was parsed, so its
// days are valid.
func (s Scope) days() (from, to pgtype.Date) {
	r, _ := submission.ParseRange(s.From, s.To) // checked by ParseScope
	return pgtype.Date{Time: r.From, Valid: true}, pgtype.Date{Time: r.To, Valid: true}
}

// Grant is a new grant: the token, shown once, and when it expires.
type Grant struct {
	Token     string    `json:"grant"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Store is the database access the service needs. *store.Store satisfies
// it.
type Store interface {
	SubmitGrantInsert(ctx context.Context, arg db.SubmitGrantInsertParams) error
	SubmitGrantRedeem(ctx context.Context, arg db.SubmitGrantRedeemParams) (int64, error)
	SubmitGrantOwner(ctx context.Context, tokenHash []byte) (uuid.UUID, error)
	SubmitGrantsDeleteExpired(ctx context.Context, now time.Time) (int64, error)
}

// Service issues and redeems grants.
type Service struct {
	st  Store
	now func() time.Time
}

// NewService returns a Service backed by st. now may be nil (time.Now).
func NewService(st Store, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{st: st, now: func() time.Time { return now().UTC() }}
}

// Issue makes a grant for user to do what sc says, redeemable once within
// TTL. Only the token's hash is stored.
func (s *Service) Issue(ctx context.Context, user uuid.UUID, sc Scope) (Grant, error) {
	raw := make([]byte, tokenBytes)
	_, _ = rand.Read(raw) // crypto/rand.Read never returns an error
	token := base64.RawURLEncoding.EncodeToString(raw)
	from, to := sc.days()
	now := s.now()
	g := Grant{Token: token, ExpiresAt: now.Add(TTL)}
	if err := s.st.SubmitGrantInsert(ctx, db.SubmitGrantInsertParams{
		TokenHash: hashToken(token), UserID: user, Action: sc.Action, Project: sc.Project,
		FromDay: from, ToDay: to, Program: sc.Program, CreatedAt: now, ExpiresAt: g.ExpiresAt,
	}); err != nil {
		return Grant{}, fmt.Errorf("storing submission grant: %w", err)
	}
	return g, nil
}

// Redeem spends token for user, who must hold it for exactly sc. It
// returns ErrOtherAccount for a grant of another user and ErrRefused for
// any other grant that doesn't qualify.
func (s *Service) Redeem(ctx context.Context, user uuid.UUID, token string, sc Scope) error {
	if !wellFormed(token) {
		return ErrRefused
	}
	hash := hashToken(token)
	from, to := sc.days()
	n, err := s.st.SubmitGrantRedeem(ctx, db.SubmitGrantRedeemParams{
		Now: s.now(), TokenHash: hash, UserID: user, Action: sc.Action, Project: sc.Project,
		FromDay: from, ToDay: to, Program: sc.Program,
	})
	if err != nil {
		return fmt.Errorf("redeeming submission grant: %w", err)
	}
	if n == 1 {
		return nil
	}
	owner, err := s.st.SubmitGrantOwner(ctx, hash)
	switch {
	case store.IsNotFound(err):
		return ErrRefused
	case err != nil:
		return fmt.Errorf("reading submission grant: %w", err)
	case owner != user:
		return ErrOtherAccount
	}
	return ErrRefused
}

// Cleanup deletes expired grants and returns how many.
func (s *Service) Cleanup(ctx context.Context) (int64, error) {
	n, err := s.st.SubmitGrantsDeleteExpired(ctx, s.now())
	if err != nil {
		return 0, fmt.Errorf("deleting expired submission grants: %w", err)
	}
	return n, nil
}

// RunCleanup runs Cleanup every interval until ctx is done.
func (s *Service) RunCleanup(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if n, err := s.Cleanup(ctx); err != nil {
				slog.ErrorContext(ctx, "submission grant cleanup failed", "err", err)
			} else if n > 0 {
				slog.InfoContext(ctx, "submission grant cleanup", "deleted", n)
			}
		}
	}
}

// hashToken is the stored form of a token.
func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// wellFormed reports whether token could be one Issue made.
func wellFormed(token string) bool {
	if len(token) != tokenLen {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil && len(raw) == tokenBytes
}
