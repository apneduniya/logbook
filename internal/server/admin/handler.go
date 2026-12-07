package admin

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/httpapi"
)

// Rate limits (docs/api/admin.md): per key, a burst of 300 refilled at 300
// a minute; per client, failed authentications, a burst of 30 refilled at
// one every two seconds.
const (
	RateBurst      = 300
	RatePerMinute  = 300
	failBurst      = 30
	failPerSecond  = 0.5
	limiterMaxKeys = 10_000
)

// msgUnauthorized is the error for a request without a live admin key.
// It is the text of Hackatime's token authentication failure.
const msgUnauthorized = "HTTP Token: Access denied."

// Auditor resolves admin keys and writes the admin.read rows; *Keys
// implements it.
type Auditor interface {
	Authenticate(ctx context.Context, key string) (Admin, error)
	AuditRead(ctx context.Context, a Admin, subjects []uuid.UUID, rec ReadRecord) error
}

// FraudReader accepts approved, named Fraud Squad users for read-only calls.
// It stays separate from the server-admin key interface.
type FraudReader interface {
	AuthenticateFraudReview(ctx context.Context, token string) (userID, appID, tokenID uuid.UUID, err error)
	AuditFraudRead(ctx context.Context, userID, appID, tokenID uuid.UUID, subjects []uuid.UUID, method, path string, params map[string]string, status int) error
}

// HandlerOptions configures a Handler.
type HandlerOptions struct {
	// Limiter limits each key; nil means a new one at RateBurst.
	Limiter *httpapi.RateLimiter
	// FailLimiter limits failed authentications per client; nil means a
	// new one.
	FailLimiter *httpapi.RateLimiter
	// ClientKey turns a request into its client's rate-limit key; nil
	// means httpapi.IPKey(false).
	ClientKey func(*http.Request) string
	// BundleExports is how many submission bundles may be exported at
	// once, server-wide; 0 means DefaultBundleExports.
	BundleExports int
	// ExportWriteTimeout is how long one write of a bundle download may
	// wait for the client to read; 0 means DefaultExportWriteTimeout.
	ExportWriteTimeout time.Duration
	// FraudReader accepts OAuth tokens approved for Fraud Squad reads.
	FraudReader FraudReader
}

// DefaultExportWriteTimeout ends a bundle download whose client stopped
// reading, freeing its export slot.
const DefaultExportWriteTimeout = 30 * time.Second

// DefaultBundleExports bounds concurrent bundle exports. Each holds one
// stored part's compressed bytes (up to an upload's 32 MiB) for as long as
// its client takes to read the stream, so the per-key rate limit alone
// would let a burst of them hold gigabytes.
const DefaultBundleExports = 4

// NewRateLimiter returns the per-key limiter.
func NewRateLimiter() *httpapi.RateLimiter {
	return httpapi.NewRateLimiter(RatePerMinute/60.0, RateBurst, limiterMaxKeys, 10*time.Minute)
}

// Handler serves /api/admin/v1/.
type Handler struct {
	svc       *Service
	auth      Auditor
	fraud     FraudReader
	limiter   *httpapi.RateLimiter
	fails     *httpapi.RateLimiter
	clientKey func(*http.Request) string
	// exports holds one token per bundle export running.
	exports chan struct{}
	// exportWriteTimeout is HandlerOptions.ExportWriteTimeout.
	exportWriteTimeout time.Duration
}

// NewHandler returns a Handler.
func NewHandler(svc *Service, auth Auditor, opts HandlerOptions) *Handler {
	if opts.Limiter == nil {
		opts.Limiter = NewRateLimiter()
	}
	if opts.FailLimiter == nil {
		opts.FailLimiter = httpapi.NewRateLimiter(failPerSecond, failBurst, limiterMaxKeys, 10*time.Minute)
	}
	if opts.ClientKey == nil {
		opts.ClientKey = httpapi.IPKey(false)
	}
	if opts.BundleExports <= 0 {
		opts.BundleExports = DefaultBundleExports
	}
	if opts.ExportWriteTimeout <= 0 {
		opts.ExportWriteTimeout = DefaultExportWriteTimeout
	}
	return &Handler{
		svc: svc, auth: auth, fraud: opts.FraudReader, limiter: opts.Limiter, fails: opts.FailLimiter, clientKey: opts.ClientKey,
		exports: make(chan struct{}, opts.BundleExports), exportWriteTimeout: opts.ExportWriteTimeout,
	}
}

// Prefix is where the admin API lives.
const Prefix = "/api/admin/v1/"

// Register mounts the routes on mux. Every other path under /api/admin/
// is 404 (after authentication), whatever its method.
func (h *Handler) Register(mux *http.ServeMux) {
	// Hackatime-compatible (user_utilities.rb at 43bde10).
	mux.Handle("GET "+Prefix+"user/info", h.route(h.userInfo))
	mux.Handle("GET "+Prefix+"user/info_batch", h.route(h.userInfoBatch))
	mux.Handle("GET "+Prefix+"user/heartbeats", h.route(h.userHeartbeats))
	mux.Handle("GET "+Prefix+"user/projects", h.route(h.userProjects))
	mux.Handle("GET "+Prefix+"user/trust_logs", h.route(h.trustLogs))
	mux.Handle("POST "+Prefix+"user/get_user_by_email", h.route(h.userByEmail))
	mux.Handle("POST "+Prefix+"user/search_fuzzy", h.route(h.searchFuzzy))
	// Logbook's own.
	mux.Handle("GET "+Prefix+"user/devices", h.route(h.userDevices))
	mux.Handle("GET "+Prefix+"user/minutes", h.route(h.userMinutes))
	mux.Handle("GET "+Prefix+"user/submissions", h.route(h.userSubmissions))
	mux.Handle("GET "+Prefix+"user/audit_log", h.route(h.userAuditLog))
	mux.Handle("GET "+Prefix+"submissions/{id}", h.route(h.submission))
	mux.Handle("GET "+Prefix+"submissions/{id}/evidence", h.route(h.submissionEvidence))
	mux.Handle("GET "+Prefix+"submissions/{id}/bundle", h.route(h.submissionBundle))
	mux.Handle("/api/admin/", h.route(func(http.ResponseWriter, *http.Request, *call) error {
		return httpapi.Errorf(http.StatusNotFound, nil, "not found")
	}))
}

// call is one authenticated admin request.
type call struct {
	admin       Admin
	p           params
	auth        Auditor
	fraudReader FraudReader
	fraudActor  *fraudActor
	r           *http.Request
	audited     bool
	// status is the error status of a request audited after it failed.
	status int
	// subjects are the users the request resolved before it failed, so a
	// failure after a user was found is still audited against that user.
	subjects []uuid.UUID
}

type fraudActor struct {
	userID, appID, tokenID uuid.UUID
}

// audit writes the request's admin.read rows: one per user it reads (none
// means the request read no user). Handlers call it once they know whom
// they read and before they write anything; the route writes it for them
// when they fail first.
func (c *call) audit(ctx context.Context, subjects ...uuid.UUID) error {
	c.audited = true
	if c.fraudActor != nil {
		return c.fraudReader.AuditFraudRead(ctx, c.fraudActor.userID, c.fraudActor.appID,
			c.fraudActor.tokenID, subjects, c.r.Method, c.r.URL.Path, c.p, c.status)
	}
	return c.auth.AuditRead(ctx, c.admin, subjects, ReadRecord{Method: c.r.Method, Path: c.r.URL.Path, Params: c.p, Status: c.status})
}

// route authenticates an admin key (Bearer), limits it, reads the
// parameters and runs f. A request f answers with an error before auditing
// is audited with the error's status. Requests the limit refuses read
// nothing and aren't audited.
func (h *Handler) route(f func(http.ResponseWriter, *http.Request, *call) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx := r.Context()
		key, ok := bearer(r)
		var a Admin
		var fraud *fraudActor
		var err error
		if ok && strings.HasPrefix(key, "lbo_") {
			if h.fraud == nil {
				err = ErrInvalidKey
			} else {
				userID, appID, tokenID, authErr := h.fraud.AuthenticateFraudReview(ctx, key)
				err = authErr
				if err == nil {
					fraud = &fraudActor{userID: userID, appID: appID, tokenID: tokenID}
				}
			}
		} else if ok {
			a, err = h.auth.Authenticate(ctx, key)
		}
		switch {
		case !ok || errors.Is(err, ErrInvalidKey) || errorStatus(err) == http.StatusUnauthorized:
			ck := "ip:" + h.clientKey(r)
			if !h.fails.Allow(ck) {
				httpapi.WriteTooManyRequests(w, r, h.fails.RetryAfter(ck))
				return
			}
			w.Header().Set("WWW-Authenticate", `Bearer realm="Logbook admin"`)
			httpapi.WriteError(w, r, httpapi.Errorf(http.StatusUnauthorized, nil, msgUnauthorized))
			return
		case err != nil:
			if errorStatus(err) == http.StatusForbidden {
				w.Header().Set("WWW-Authenticate", `Bearer realm="Logbook admin", error="insufficient_scope", scope="fraud_review"`)
			}
			httpapi.WriteError(w, r, err)
			return
		}
		lk := "key:" + a.KeyID.String()
		if fraud != nil {
			lk = "fraud:" + fraud.userID.String() + ":" + fraud.appID.String()
		}
		if !h.limiter.Allow(lk) {
			httpapi.WriteTooManyRequests(w, r, h.limiter.RetryAfter(lk))
			return
		}
		c := &call{admin: a, auth: h.auth, fraudReader: h.fraud, fraudActor: fraud, r: r}
		if c.p, err = readParams(r); err != nil {
			c.p = params{}
			err = paramsError(err)
		} else {
			err = f(w, r, c)
		}
		if err == nil {
			return
		}
		if !c.audited {
			c.status = http.StatusInternalServerError
			if he := (*httpapi.Error)(nil); errors.As(err, &he) {
				c.status = he.Status
			}
			if aerr := c.audit(ctx, c.subjects...); aerr != nil {
				slog.ErrorContext(ctx, "auditing a failed admin request", "err", aerr, "path", r.URL.Path)
				err = aerr
			}
		}
		httpapi.WriteError(w, r, err)
	})
}

func errorStatus(err error) int {
	var he *httpapi.Error
	if errors.As(err, &he) {
		return he.Status
	}
	return 0
}

func paramsError(err error) error {
	if errors.Is(err, errBodyTooLarge) {
		return httpapi.Errorf(http.StatusRequestEntityTooLarge, err, "%s", err.Error())
	}
	if errors.Is(err, errBadJSON) || errors.Is(err, errBadForm) {
		return httpapi.Errorf(http.StatusBadRequest, err, "%s", err.Error())
	}
	return err
}

// bearer returns the request's Bearer credential. Cookies, the api_key
// query parameter and Basic credentials are never read.
func bearer(r *http.Request) (string, bool) {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	scheme, cred, found := strings.Cut(h, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	cred = strings.TrimSpace(cred)
	return cred, cred != ""
}

// Hackatime's errors (render_helpers.rb: render_error is 422).
func unprocessable(msg string) error {
	return httpapi.Errorf(http.StatusUnprocessableEntity, nil, "%s", msg)
}

func notFound(msg string) error {
	return httpapi.Errorf(http.StatusNotFound, nil, "%s", msg)
}

// errUserNotFound is find_user_by_id's 404.
var errUserNotFound = notFound("user not found")

// user resolves find_user_by_id's id (params[:id] || params[:user_id]):
// 422 "who?" when blank, 404 "user not found" when no user has that
// public id.
func (h *Handler) user(ctx context.Context, c *call) (UserRow, error) {
	raw, ok := c.p["id"]
	if !ok {
		raw = c.p["user_id"]
	}
	if strings.TrimSpace(raw) == "" {
		return UserRow{}, unprocessable("who?")
	}
	id, ok := railsID(raw)
	if !ok {
		return UserRow{}, errUserNotFound
	}
	u, err := h.svc.User(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return UserRow{}, errUserNotFound
	}
	if err == nil {
		c.subjects = append(c.subjects, u.ID)
	}
	return u, err
}

// writeJSON audits the request with subjects, then writes v.
func writeJSON(w http.ResponseWriter, r *http.Request, c *call, v any, subjects ...uuid.UUID) error {
	if err := c.audit(r.Context(), subjects...); err != nil {
		return err
	}
	httpapi.WriteJSON(w, http.StatusOK, v)
	return nil
}
