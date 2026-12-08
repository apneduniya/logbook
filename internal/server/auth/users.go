package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
)

const (
	maxDisplayName = 100
	maxEmail       = 254
	// sequentialUsernameTries is how many of base, base2, ... we try before
	// switching to random suffixes.
	sequentialUsernameTries = 20
	randomUsernameTries     = 10
)

// signInIdentity is a verified identity ready to become (or match) a Logbook user.
type signInIdentity struct {
	hcaID    string
	username string // preferred base username, already sanitized
	// randomSuffix skips base, base2, ... and goes straight to a random
	// numeric suffix. Used for the generic fallback name, so it neither
	// reveals how many such accounts exist nor wastes tries on taken names.
	randomSuffix bool
	displayName  string
	email        string
	slackID      string
}

// slackIDRe is a Slack member ID, in upper case: U (or W, on Enterprise
// Grid) and 8 to 12 letters or digits.
var slackIDRe = regexp.MustCompile(`^[UW][A-Z0-9]{8,12}$`)

func signInFromHCA(id hcaIdentity) signInIdentity {
	base := baseUsername(id)
	return signInIdentity{
		hcaID:        id.ID,
		username:     base,
		randomSuffix: base == fallbackUsername,
		displayName:  clip(strings.TrimSpace(id.FirstName+" "+id.LastName), maxDisplayName),
		email:        clip(strings.ToLower(strings.TrimSpace(id.PrimaryEmail)), maxEmail),
		slackID:      cleanSlackID(id.SlackID),
	}
}

// cleanSlackID is the Slack ID HCA reported in upper case, the form every
// comparison uses, or "" when it isn't a Slack member ID.
func cleanSlackID(raw string) string {
	id := strings.ToUpper(strings.TrimSpace(raw))
	if !slackIDRe.MatchString(id) {
		return ""
	}
	return id
}

// clip truncates s to at most n bytes without splitting a UTF-8 sequence.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// upsertUser returns the user for in.hcaID, creating it with a unique
// username on first sign-in and refreshing name, email and Slack ID
// afterwards. The username never changes after creation.
//
// A Slack ID links to one account only. When HCA reports one that another
// account already holds, this account signs in without one: the Slack ID
// decides maker-admin access, bans and Fraud Squad rosters, so it never
// moves between accounts by itself.
func (s *Service) upsertUser(ctx context.Context, in signInIdentity) (db.User, error) {
	u, err := s.st.GetUserByHCAID(ctx, in.hcaID)
	switch {
	case err == nil:
		return s.updateProfile(ctx, u, in)
	case !store.IsNotFound(err):
		return db.User{}, fmt.Errorf("looking up user by identity: %w", err)
	}

	first := 0
	if in.randomSuffix {
		first = sequentialUsernameTries
	}
	for i := first; i < sequentialUsernameTries+randomUsernameTries; i++ {
		name := usernameCandidate(in.username, i)
		if i >= sequentialUsernameTries {
			name = in.username + randomDigits(6)
		}
		if !usableUsername(name) {
			continue
		}
		taken, err := s.st.UsernameExists(ctx, name)
		if err != nil {
			return db.User{}, fmt.Errorf("checking username: %w", err)
		}
		if taken {
			continue
		}
		u, err := s.insertUser(ctx, in, name)
		if isUsernameConflict(err) {
			continue // lost a race for this name; try the next one
		}
		if err != nil {
			return db.User{}, fmt.Errorf("creating user: %w", err)
		}
		return u, nil
	}
	return db.User{}, errors.New("creating user: no free username")
}

// updateProfile refreshes an existing user's name, email and Slack ID, and
// signs them in without a Slack ID another account holds (upsertUser).
func (s *Service) updateProfile(ctx context.Context, u db.User, in signInIdentity) (db.User, error) {
	if u.DisplayName == in.displayName && u.Email == in.email && u.SlackID == in.slackID {
		return u, nil
	}
	updated, err := s.st.UpdateSignInProfile(ctx, db.UpdateSignInProfileParams{
		ID: u.ID, DisplayName: in.displayName, Email: in.email, SlackID: in.slackID,
	})
	if isSlackIDConflict(err) && in.slackID != "" {
		slog.WarnContext(ctx, "Slack ID from Hack Club Auth is linked to another account; signing in without it", "user_id", u.ID)
		in.slackID = ""
		return s.updateProfile(ctx, u, in)
	}
	if err != nil {
		return db.User{}, fmt.Errorf("updating user profile: %w", err)
	}
	return updated, nil
}

// insertUser creates the user for in with username name, without a Slack
// ID another account holds (upsertUser).
func (s *Service) insertUser(ctx context.Context, in signInIdentity, name string) (db.User, error) {
	u, err := s.st.InsertSignInUser(ctx, db.InsertSignInUserParams{
		HcaID: in.hcaID, Username: name, DisplayName: in.displayName, Email: in.email, SlackID: in.slackID,
	})
	if isSlackIDConflict(err) && in.slackID != "" {
		slog.WarnContext(ctx, "Slack ID from Hack Club Auth is linked to another account; creating the account without it")
		in.slackID = ""
		return s.insertUser(ctx, in, name)
	}
	return u, err
}

func isUsernameConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_username_key"
}

// isSlackIDConflict reports whether err is another account holding the
// Slack ID (migrations 00014 and 00016 make it unique, in any case).
func isSlackIDConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		(pgErr.ConstraintName == "users_slack_id_unique_idx" || pgErr.ConstraintName == "users_slack_id_casefold_unique_idx")
}

func randomDigits(n int) string {
	var b strings.Builder
	for range n {
		d, _ := rand.Int(rand.Reader, big.NewInt(10)) // crypto/rand never fails
		b.WriteString(d.String())
	}
	return b.String()
}
