package submissions

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/apneduniya/logbook/internal/server/oauth"
	"github.com/apneduniya/logbook/internal/server/store/db"
)

// SubmitterQuery is a program's question about a submission (ADR 0023):
// was it made by this Logbook username, or by the account with this linked
// Slack ID? Exactly one is set. The answer is only yes, no, or, for a Slack
// ID when the submitter's account has linked none, can't tell, so a program
// can bind a review link to the applicant it already knows without
// reviewers ever seeing who submitted.
type SubmitterQuery struct {
	Username string `json:"username"`
	SlackID  string `json:"slack_id"`
}

var (
	// usernameRe mirrors the users.username CHECK constraint.
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{2,39}$`)
	// slackIDRe is a Slack member id, as package oauth checks them.
	slackIDRe = regexp.MustCompile(`^U[A-Z0-9]{8,12}$`)
)

// clean trims q, upper-cases its Slack ID and checks that it names one
// account in a valid form (ErrInvalid otherwise).
func (q SubmitterQuery) clean() (SubmitterQuery, error) {
	q.Username = strings.TrimSpace(q.Username)
	q.SlackID = strings.ToUpper(strings.TrimSpace(q.SlackID))
	switch {
	case (q.Username == "") == (q.SlackID == ""):
		return q, fmt.Errorf("%w: give exactly one of username or slack_id", ErrInvalid)
	case q.Username != "" && !usernameRe.MatchString(q.Username):
		return q, fmt.Errorf("%w: username isn't a Logbook username", ErrInvalid)
	case q.SlackID != "" && !slackIDRe.MatchString(q.SlackID):
		return q, fmt.Errorf("%w: slack_id isn't a Slack member ID", ErrInvalid)
	}
	return q, nil
}

// answer says whether the account with username and slackID ("" when it
// linked none) is the one a cleaned q names: true or false, or nil when q
// asks by Slack ID and the account has linked none, so Logbook can't tell.
// Most accounts link their Slack ID only when they next sign in through
// Hack Club Auth, so that is no evidence against the applicant. Usernames
// compare without case, as the users table compares them.
func (q SubmitterQuery) answer(username, slackID string) *bool {
	var match bool
	switch {
	case q.Username != "":
		match = strings.EqualFold(q.Username, username)
	case slackID == "":
		return nil
	default:
		match = strings.EqualFold(q.SlackID, slackID)
	}
	return &match
}

// CheckSubmitterByToken answers q about the submission a review token
// names, for a member (owner or reviewer) of its live program. Anyone
// else, and a submission with no program, is ErrForbidden; an unknown
// token is ErrNotFound and a withdrawn submission ErrWithdrawn, as on the
// review link. The answer is SubmitterQuery.answer's: nil for can't tell.
// Audited submission.submitter_check; the caller rate-limits it.
func (s *Service) CheckSubmitterByToken(ctx context.Context, member uuid.UUID, token string, q SubmitterQuery) (*bool, error) {
	q, err := q.clean()
	if err != nil {
		return nil, err
	}
	sub, err := s.byToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if sub.Status == StatusWithdrawn {
		return nil, ErrWithdrawn
	}
	if !sub.ProgramAppID.Valid {
		return nil, fmt.Errorf("%w: this submission isn't addressed to a program", ErrForbidden)
	}
	app := uuid.UUID(sub.ProgramAppID.Bytes)
	if _, err := s.members.GetApp(ctx, member, app); err != nil {
		if errors.Is(err, oauth.ErrNotFound) {
			return nil, fmt.Errorf("%w: only the program's owner and reviewers can check its submissions", ErrForbidden)
		}
		return nil, fmt.Errorf("checking membership: %w", err)
	}
	return s.checkSubmitter(ctx, member, app, sub.ID, q)
}

// CheckSubmitterOfProgram answers q about one submission addressed to app,
// for the app's own client-credentials token: ErrNotFound unless the
// submission is addressed to app. Audited as CheckSubmitterByToken.
func (s *Service) CheckSubmitterOfProgram(ctx context.Context, app, id uuid.UUID, q SubmitterQuery) (*bool, error) {
	q, err := q.clean()
	if err != nil {
		return nil, err
	}
	sub, err := s.st.SubmissionOfProgram(ctx, db.SubmissionOfProgramParams{ID: id, AppID: pgtype.UUID{Bytes: app, Valid: true}})
	if err != nil {
		return nil, notFound(err, ErrNotFound, "reading submission")
	}
	return s.checkSubmitter(ctx, uuid.Nil, app, sub.ID, q)
}

// checkSubmitter answers a cleaned q about submission id and writes the
// audit entry, with what was asked, so a program probing many accounts
// shows in the audit log. actor is the member who asked, or uuid.Nil for
// the program's own token.
func (s *Service) checkSubmitter(ctx context.Context, actor, app, id uuid.UUID, q SubmitterQuery) (*bool, error) {
	names, err := s.st.SubmissionSubmitterNames(ctx, id)
	if err != nil {
		return nil, notFound(err, ErrNotFound, "reading the submitter")
	}
	match := q.answer(names.Username, names.SlackID)
	data := map[string]any{"program_id": app, "via": "member", "match": match}
	if actor == uuid.Nil {
		data["via"] = "program token"
	}
	if q.Username != "" {
		data["username"] = q.Username
	} else {
		data["slack_id"] = q.SlackID
	}
	if err := audit(ctx, s.st, actor, "submission.submitter_check", id, data); err != nil {
		return nil, err
	}
	return match, nil
}
