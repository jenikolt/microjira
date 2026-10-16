// middleware.go is the session check in front of the /api/v1 pipeline of A-8.
package auth

import (
	"context"
	"net/http"

	"microjira/internal/security"
)

// sessionKey is the context key of the Session; unexported on purpose.
type sessionKey struct{}

// SessionFromContext returns the Session the Middleware stored for this
// request.
func SessionFromContext(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(sessionKey{}).(Session)

	return session, ok
}

// publicPath reports whether the one operation without a session may pass.
// Everything else under /api/v1 needs a valid cookie (A-8).
func publicPath(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/login"
}

// Middleware answers deny for every request that does not carry a valid session
// and stores the Session of the others in the context. It runs before the
// request validator, so an anonymous request never learns whether its body was
// well formed (A-8). A session that was last touched more than an hour ago
// slides now, and the browser gets the refreshed cookie.
func Middleware(svc *Service, deny func(http.ResponseWriter, *http.Request)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if publicPath(r) {
				next.ServeHTTP(w, r)

				return
			}

			cookie, err := r.Cookie(svc.CookieName())
			if err != nil {
				deny(w, r)

				return
			}

			session, needsTouch, err := svc.Validate(r.Context(), cookie.Value)
			if err != nil {
				// The signature of deny has no room for a 500, so a database
				// failure is logged here and denied like a missing session.
				svc.logger.ErrorContext(r.Context(), "session check failed", "err", err)
				deny(w, r)

				return
			}

			if session.ID == 0 {
				deny(w, r)

				return
			}

			if needsTouch {
				svc.touch(w, r, cookie.Value, session)
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, session)))
		})
	}
}

// touch slides an old session and sends the refreshed cookie. A failed touch
// leaves the session valid for this request (A-8).
func (s *Service) touch(w http.ResponseWriter, r *http.Request, token string, session Session) {
	if err := s.Touch(r.Context(), session.ID); err != nil {
		s.logger.WarnContext(r.Context(), "session touch failed", "err", err)

		return
	}

	https := security.ClientFromContext(r.Context()).HTTPS
	http.SetCookie(w, s.SessionCookie(token, https))
}
