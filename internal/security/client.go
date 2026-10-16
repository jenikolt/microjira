// Package security holds the request hardening of A-8: the trusted proxies and
// the client address of a request, the security headers, the body media type
// rule and the CSRF guard. It imports neither internal/auth nor internal/app.
package security

import (
	"context"
	"net/http"
	"net/netip"
	"strings"
)

// TrustedProxies is the set of networks whose forwarding headers this Instance
// trusts, from MICROJIRA_TRUSTED_PROXIES (A-5, A-8).
type TrustedProxies struct {
	prefixes []netip.Prefix
}

// NewTrustedProxies wraps the CIDRs of config.Config.TrustedProxies; config
// already parsed and masked them (A-5), so there is no second parser here.
func NewTrustedProxies(prefixes []netip.Prefix) TrustedProxies {
	return TrustedProxies{prefixes: prefixes}
}

// Contains reports whether addr belongs to one of the trusted networks. An
// IPv4-in-IPv6 address is unmapped first, so a 10.0.0.0/8 prefix also matches
// ::ffff:10.0.0.2.
func (t TrustedProxies) Contains(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}

	addr = addr.Unmap()

	for _, prefix := range t.prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

// Client is the caller of one request: the IP the login throttle counts and
// whether the browser reached the Instance over HTTPS, which decides the Secure
// flag of the session cookie (A-8).
type Client struct {
	IP    netip.Addr
	HTTPS bool
}

// clientKey is the context key of the Client; unexported on purpose.
type clientKey struct{}

// ClientFromContext returns the Client ClientInfo stored for this request. A
// request that did not pass through ClientInfo carries the zero Client.
func ClientFromContext(ctx context.Context) Client {
	client, _ := ctx.Value(clientKey{}).(Client)

	return client
}

// ClientInfo stores the Client of every request in its context (A-8). The peer
// address and the forwarding headers are read here and nowhere else.
func ClientInfo(proxies TrustedProxies) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			client := clientOf(r, proxies)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientKey{}, client)))
		})
	}
}

// clientOf derives the Client of one request: the peer address, or the
// X-Forwarded-For chain when that peer is a trusted proxy (A-8).
func clientOf(r *http.Request, proxies TrustedProxies) Client {
	peer := peerAddr(r)
	https := r.TLS != nil

	if !proxies.Contains(peer) {
		// No trusted proxy in front: the forwarding headers mean nothing.
		return Client{IP: peer, HTTPS: https}
	}

	if !https {
		https = forwardedHTTPS(r)
	}

	return Client{IP: forwardedIP(r, proxies, peer), HTTPS: https}
}

// peerAddr is the address of the connection, unmapped. It is the zero Addr when
// RemoteAddr is not a host:port pair.
func peerAddr(r *http.Request) netip.Addr {
	addrPort, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}

	return addrPort.Addr().Unmap()
}

// forwardedHTTPS reports whether a trusted proxy terminated HTTPS, read from the
// first X-Forwarded-Proto value (A-8).
func forwardedHTTPS(r *http.Request) bool {
	proto, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")

	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// forwardedIP walks the X-Forwarded-For entries right to left and returns the
// first one that is not a trusted proxy; when every hop is trusted, the
// left-most entry is the client. A chain the Instance cannot parse is not
// trustworthy, so the peer address stands (A-8).
func forwardedIP(r *http.Request, proxies TrustedProxies, peer netip.Addr) netip.Addr {
	entries := forwardedEntries(r)
	if len(entries) == 0 {
		return peer
	}

	for i := len(entries) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(entries[i])
		if err != nil {
			return peer
		}

		addr = addr.Unmap()

		if !proxies.Contains(addr) {
			return addr
		}
	}

	leftmost, err := netip.ParseAddr(entries[0])
	if err != nil {
		return peer
	}

	return leftmost.Unmap()
}

// forwardedEntries splits every X-Forwarded-For line into its entries, in
// header order.
func forwardedEntries(r *http.Request) []string {
	var entries []string

	for _, line := range r.Header.Values("X-Forwarded-For") {
		for _, entry := range strings.Split(line, ",") {
			entry = strings.TrimSpace(entry)
			if entry != "" {
				entries = append(entries, entry)
			}
		}
	}

	return entries
}
