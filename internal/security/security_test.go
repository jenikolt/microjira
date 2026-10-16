package security_test

import (
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"microjira/internal/security"
)

// testHost is the Host header of the CSRF tests: the plain-HTTP LAN address of
// an Instance (ADR 0005).
const testHost = "192.168.1.10:8080"

// TestClientInfo proves AC-9: an untrusted peer keeps its own address and the
// forwarding headers are ignored; a trusted peer gets the client from
// X-Forwarded-For right to left and HTTPS from X-Forwarded-Proto.
func TestClientInfo(t *testing.T) {
	proxies := security.NewTrustedProxies([]netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("192.168.0.0/16"),
	})

	tests := []struct {
		name      string
		remote    string
		header    http.Header
		tls       bool
		wantIP    string
		wantHTTPS bool
	}{
		{
			name:   "untrusted peer ignores X-Forwarded-For and X-Forwarded-Proto",
			remote: "198.51.100.9:43120",
			header: http.Header{
				"X-Forwarded-For":   {"203.0.113.7"},
				"X-Forwarded-Proto": {"https"},
			},
			wantIP: "198.51.100.9",
		},
		{
			name:   "trusted peer takes the first untrusted hop from the right",
			remote: "10.0.0.2:43120",
			header: http.Header{"X-Forwarded-For": {"203.0.113.7, 10.0.0.5"}},
			wantIP: "203.0.113.7",
		},
		{
			name:      "trusted peer with X-Forwarded-Proto https",
			remote:    "10.0.0.2:43120",
			header:    http.Header{"X-Forwarded-Proto": {"https"}},
			wantIP:    "10.0.0.2",
			wantHTTPS: true,
		},
		{
			name:   "trusted peer without forwarding headers keeps its address",
			remote: "10.0.0.2:43120",
			wantIP: "10.0.0.2",
		},
		{
			name:   "every hop trusted means the left-most entry",
			remote: "10.0.0.2:43120",
			header: http.Header{"X-Forwarded-For": {"10.1.1.1, 192.168.0.7"}},
			wantIP: "10.1.1.1",
		},
		{
			name:   "unparseable entry keeps the peer address",
			remote: "10.0.0.2:43120",
			header: http.Header{"X-Forwarded-For": {"203.0.113.7, not-an-address"}},
			wantIP: "10.0.0.2",
		},
		{
			name:   "IPv4-in-IPv6 peer is unmapped before the trusted test",
			remote: "[::ffff:10.0.0.2]:43120",
			header: http.Header{"X-Forwarded-For": {"203.0.113.7"}},
			wantIP: "203.0.113.7",
		},
		{
			name:   "forwarded IP in IPv6 form is unmapped",
			remote: "10.0.0.2:43120",
			header: http.Header{"X-Forwarded-For": {"::ffff:203.0.113.7"}},
			wantIP: "203.0.113.7",
		},
		{
			name:      "TLS peer is HTTPS",
			remote:    "198.51.100.9:43120",
			tls:       true,
			wantIP:    "198.51.100.9",
			wantHTTPS: true,
		},
		{
			name:   "unparseable RemoteAddr is the zero address",
			remote: "not-an-address",
			wantIP: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://"+testHost+"/api/v1/auth/login", nil)
			req.RemoteAddr = tt.remote
			for name, values := range tt.header {
				req.Header[name] = values
			}
			if tt.tls {
				req.TLS = &tls.ConnectionState{}
			}

			got := clientOf(t, proxies, req)

			if tt.wantIP == "" {
				if got.IP.IsValid() {
					t.Errorf("IP: got %q, want the zero address", got.IP.String())
				}
			} else if want := tt.wantIP; got.IP.String() != want {
				t.Errorf("IP: got %q, want %q", got.IP.String(), want)
			}
			if got.HTTPS != tt.wantHTTPS {
				t.Errorf("HTTPS: got %v, want %v", got.HTTPS, tt.wantHTTPS)
			}
		})
	}
}

// clientOf runs one request through ClientInfo and returns what the inner
// handler reads from the context.
func clientOf(t *testing.T, proxies security.TrustedProxies, req *http.Request) security.Client {
	t.Helper()

	var got security.Client

	handler := security.ClientInfo(proxies)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = security.ClientFromContext(r.Context())
	}))
	handler.ServeHTTP(httptest.NewRecorder(), req)

	return got
}

// TestCSRF proves AC-10: CrossOriginProtection rejects a foreign Origin and a
// cross-site fetch, accepts the request's own origin and a safe method, and
// follows SetPublicURL.
func TestCSRF(t *testing.T) {
	csrf := security.NewCSRF()

	handler := csrf.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	send := func(method, origin, fetchSite string) int {
		req := httptest.NewRequest(method, "http://"+testHost+"/api/v1/projects", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if fetchSite != "" {
			req.Header.Set("Sec-Fetch-Site", fetchSite)
		}

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec.Code
	}

	t.Run("foreign origin is rejected", func(t *testing.T) {
		if got := send(http.MethodPost, "http://evil.example", ""); got != http.StatusForbidden {
			t.Fatalf("status: got %d, want %d", got, http.StatusForbidden)
		}
	})

	t.Run("cross-site fetch is rejected", func(t *testing.T) {
		if got := send(http.MethodPost, "", "cross-site"); got != http.StatusForbidden {
			t.Fatalf("status: got %d, want %d", got, http.StatusForbidden)
		}
	})

	t.Run("own origin passes", func(t *testing.T) {
		if got := send(http.MethodPost, "http://"+testHost, ""); got != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d", got, http.StatusNoContent)
		}
	})

	t.Run("safe method with a foreign origin passes", func(t *testing.T) {
		if got := send(http.MethodGet, "http://evil.example", ""); got != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d", got, http.StatusNoContent)
		}
	})

	t.Run("public URL becomes a trusted origin", func(t *testing.T) {
		if err := csrf.SetPublicURL("http://nas.local:8080/"); err != nil {
			t.Fatalf("SetPublicURL: %v", err)
		}

		if got := send(http.MethodPost, "http://nas.local:8080", ""); got != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d", got, http.StatusNoContent)
		}
	})

	t.Run("clearing the public URL forgets the origin", func(t *testing.T) {
		if err := csrf.SetPublicURL(""); err != nil {
			t.Fatalf("SetPublicURL: %v", err)
		}

		if got := send(http.MethodPost, "http://nas.local:8080", ""); got != http.StatusForbidden {
			t.Fatalf("status: got %d, want %d", got, http.StatusForbidden)
		}
	})

	t.Run("public URL without a host is an error", func(t *testing.T) {
		if err := csrf.SetPublicURL("nas.local:8080"); err == nil {
			t.Fatal("SetPublicURL: got nil, want an error")
		}
	})
}

// TestRequireBodyMediaType proves AC-11: only a JSON or multipart body passes a
// mutating request; a request without a body passes whatever its method.
func TestRequireBodyMediaType(t *testing.T) {
	deny := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnsupportedMediaType)
	}
	handler := security.RequireBodyMediaType(deny)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	tests := []struct {
		name        string
		method      string
		contentType string
		body        io.Reader
		want        int
	}{
		{
			name:        "text/plain body",
			method:      http.MethodPost,
			contentType: "text/plain",
			body:        strings.NewReader("hello"),
			want:        http.StatusUnsupportedMediaType,
		},
		{
			name:        "json with charset",
			method:      http.MethodPost,
			contentType: "application/json; charset=utf-8",
			body:        strings.NewReader("{}"),
			want:        http.StatusNoContent,
		},
		{
			name:        "multipart with boundary",
			method:      http.MethodPost,
			contentType: "multipart/form-data; boundary=x",
			body:        strings.NewReader("--x--"),
			want:        http.StatusNoContent,
		},
		{
			name:        "body without a Content-Type",
			method:      http.MethodPost,
			contentType: "",
			body:        strings.NewReader("{}"),
			want:        http.StatusUnsupportedMediaType,
		},
		{
			name:   "body of unknown length counts as a body",
			method: http.MethodPost,
			body:   unknownLengthReader{},
			want:   http.StatusUnsupportedMediaType,
		},
		{
			name:   "POST without a body and without a Content-Type",
			method: http.MethodPost,
			want:   http.StatusNoContent,
		},
		{
			name:   "DELETE without a body",
			method: http.MethodDelete,
			want:   http.StatusNoContent,
		},
		{
			name:        "GET with a foreign Content-Type",
			method:      http.MethodGet,
			contentType: "text/plain",
			body:        strings.NewReader("hello"),
			want:        http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "http://"+testHost+"/api/v1/projects", tt.body)
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status: got %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

// unknownLengthReader is a body of no declared length: httptest.NewRequest then
// leaves ContentLength at -1.
type unknownLengthReader struct{}

// Read reports the end of the stream.
func (unknownLengthReader) Read([]byte) (int, error) {
	return 0, io.EOF
}

// TestHeaders proves AC-12: every response carries the A-8 headers with the
// exact CSP, and no Strict-Transport-Security.
func TestHeaders(t *testing.T) {
	const wantCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data: https:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

	handler := security.Headers(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("body"))
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://"+testHost+"/healthz", nil))

	if got := rec.Header().Get("Content-Security-Policy"); got != wantCSP {
		t.Errorf("Content-Security-Policy:\n got %q\nwant %q", got, wantCSP)
	}
	if got, want := rec.Header().Get("X-Content-Type-Options"), "nosniff"; got != want {
		t.Errorf("X-Content-Type-Options: got %q, want %q", got, want)
	}
	if got, want := rec.Header().Get("Referrer-Policy"), "no-referrer"; got != want {
		t.Errorf("Referrer-Policy: got %q, want %q", got, want)
	}
	if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("Strict-Transport-Security: got %q, want no header", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin: got %q, want no header", got)
	}
	if rec.Code != http.StatusTeapot {
		t.Errorf("status: got %d, want %d", rec.Code, http.StatusTeapot)
	}
	if got, want := rec.Body.String(), "body"; got != want {
		t.Errorf("body: got %q, want %q", got, want)
	}
}
