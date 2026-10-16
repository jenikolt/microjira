// security.go holds the security headers, the body media type rule and the CSRF
// guard of A-8.
package security

import (
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"sync/atomic"
)

// contentSecurityPolicy is the A-8 policy, verbatim. The SPA is served from the
// same origin, so 'self' covers its scripts, its styles and its API calls, and
// Attachments may come from https: hosts (011).
const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// jsonMediaType and multipartMediaType are the two body types a mutating
// request may carry; uploads use the second one (A-8, A-12).
const (
	jsonMediaType      = "application/json"
	multipartMediaType = "multipart/form-data"
)

// Headers sets the A-8 response headers before the inner handler runs. There is
// no Strict-Transport-Security (an Instance serves plain HTTP on a LAN) and no
// CORS header.
func Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", contentSecurityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")

		next.ServeHTTP(w, r)
	})
}

// RequireBodyMediaType calls deny when a request that changes state carries a
// body that is neither application/json nor multipart/form-data, which the
// caller answers with 415 unsupported_media_type (A-8). A request without a
// body passes with and without a Content-Type, whatever its method.
func RequireBodyMediaType(deny func(http.ResponseWriter, *http.Request)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// ContentLength -1 means "a body of unknown length", which is a body.
			if !mutating(r.Method) || r.ContentLength == 0 {
				next.ServeHTTP(w, r)

				return
			}

			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || (mediaType != jsonMediaType && mediaType != multipartMediaType) {
				deny(w, r)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// mutating reports whether method can change state and therefore may carry a
// body (A-8).
func mutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// CSRF guards every unsafe request with http.CrossOriginProtection (A-8). The
// public URL of the Instance is one more trusted origin, and 009 changes it at
// runtime: the stdlib value cannot forget an origin, so this type builds a new
// protection and swaps it in.
type CSRF struct {
	current atomic.Pointer[http.CrossOriginProtection]
}

// NewCSRF returns a CSRF that trusts only the Origin of the request itself.
func NewCSRF() *CSRF {
	csrf := &CSRF{}
	csrf.current.Store(http.NewCrossOriginProtection())

	return csrf
}

// SetPublicURL replaces the protection with one that also trusts the origin of
// publicURL. An empty string trusts no extra origin.
func (c *CSRF) SetPublicURL(publicURL string) error {
	protection := http.NewCrossOriginProtection()

	if publicURL != "" {
		origin, err := originOf(publicURL)
		if err != nil {
			return err
		}

		if err := protection.AddTrustedOrigin(origin); err != nil {
			return fmt.Errorf("trusted origin %s: %w", origin, err)
		}
	}

	c.current.Store(protection)

	return nil
}

// originOf reduces a URL to the scheme://host origin AddTrustedOrigin accepts.
func originOf(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("public url %q: %w", rawURL, err)
	}

	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("public url %q: scheme and host are required", rawURL)
	}

	return u.Scheme + "://" + u.Host, nil
}

// Handler answers a cross-origin request with 403 and the stdlib message. The
// contract has no error code for this answer, so the text body stands (A-8).
func (c *CSRF) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := c.current.Load().Check(r); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)

			return
		}

		next.ServeHTTP(w, r)
	})
}
