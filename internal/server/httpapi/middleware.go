package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"runtime/debug"
	"strings"
	"time"
)

type requestIDKey struct{}

// RequestID tags each request with a random id, exposed as X-Request-Id.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b [8]byte
		_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error
		id := hex.EncodeToString(b[:])
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

// RequestIDFrom returns the request id set by RequestID.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach Flush on the real writer (needed for SSE).
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Logger logs one line per request. It never logs query strings, bodies or
// headers, which may carry API keys, nor a review link's token: the path is
// logged as LoggedPath gives it.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.InfoContext(r.Context(), "http",
			"method", r.Method, "path", LoggedPath(r), "status", rec.status,
			"dur_ms", time.Since(start).Milliseconds(), "req_id", RequestIDFrom(r.Context()))
	})
}

// tokenPathPrefix is the path under which the next segment is a
// credential: a review link's token (ADR 0020).
const tokenPathPrefix = "/api/v1/review/" //nolint:gosec // a path prefix, not a credential

// LoggedPath is the request's path as logs may record it: with the segment
// after /api/v1/review/ replaced by {token} (matched on the cleaned path,
// in any case, whether or not a route matched: a CORS preflight, a 404 or
// a redirect carries the token too), and a path whose route pattern names
// a {token} logged as that pattern. The maker Admin panel's routes, which
// share the prefix but start with a literal segment (adminPanelRoute), are
// logged as they are, like every other path.
func LoggedPath(r *http.Request) string {
	clean := path.Clean("/" + r.URL.Path)
	if len(clean) >= len(tokenPathPrefix) && strings.EqualFold(clean[:len(tokenPathPrefix)], tokenPathPrefix) &&
		!adminPanelRoute(r.Pattern) {
		rest := clean[len(tokenPathPrefix):]
		if _, after, ok := strings.Cut(rest, "/"); ok {
			return tokenPathPrefix + "{token}/" + after
		}
		return tokenPathPrefix + "{token}"
	}
	if strings.Contains(r.Pattern, "{token}") {
		if _, p, ok := strings.Cut(r.Pattern, " "); ok {
			return p
		}
		return r.Pattern
	}
	return r.URL.Path
}

// adminPanelRoute reports whether pattern, the route a request matched, is
// under /api/v1/review/ with a literal segment there (GET
// /api/v1/review/oauth-apps, POST /api/v1/review/users/ban): such a path
// holds no review-link token. A request no route matched has no pattern,
// and stays redacted.
func adminPanelRoute(pattern string) bool {
	_, p, found := strings.Cut(pattern, " ")
	if !found {
		p = pattern
	}
	rest, ok := strings.CutPrefix(p, tokenPathPrefix)
	return ok && rest != "" && !strings.HasPrefix(rest, "{") && !strings.Contains(p, "{token}")
}

// Recover turns panics into 500 responses and logs the stack.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() { //nolint:contextcheck // uses r.Context() via WriteError
			if p := recover(); p != nil {
				if err, ok := p.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(p)
				}
				slog.ErrorContext(r.Context(), "panic", "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
				WriteError(w, r, fmt.Errorf("panic: %v", p))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders sets conservative defaults on every response.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}
