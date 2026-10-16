// throttle.go holds the in-memory login throttle of A-8.
package auth

import (
	"math"
	"net/netip"
	"sync"
	"time"

	"microjira/internal/clock"
)

// Throttle limits the login attempts of one Instance: per client IP and in
// total, both inside a rolling window (A-8).
const (
	// throttleWindow is the 15 minutes a failure is counted.
	throttleWindow = 15 * time.Minute
	// throttlePerIPLimit is the number of failures one IP may cause inside the
	// window before it is blocked.
	throttlePerIPLimit = 5
	// throttleGlobalLimit is the number of failures all IPs may cause inside
	// the window before every further attempt is blocked.
	throttleGlobalLimit = 30
)

// Throttle counts the failed logins of the last 15 minutes, per IP and
// globally. It lives in memory only: a restart forgets the failures (A-8).
type Throttle struct {
	mu     sync.Mutex
	clk    clock.Clock
	perIP  map[netip.Addr][]time.Time
	global []time.Time
}

// NewThrottle returns an empty Throttle that reads time from clk.
func NewThrottle(clk clock.Clock) *Throttle {
	return &Throttle{clk: clk, perIP: make(map[netip.Addr][]time.Time)}
}

// Blocked reports whether the next login attempt of ip must be refused, and for
// how many seconds. A blocked IP waits until the oldest counted failure of the
// limit that is hit leaves the window; with both limits hit, the later of the
// two moments decides (A-8).
func (t *Throttle) Blocked(ip netip.Addr) (retryAfterSeconds int32, blocked bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.clk.Now()
	t.prune(now)

	wait, blocked := time.Duration(0), false

	if failures := t.perIP[ip]; len(failures) >= throttlePerIPLimit {
		wait, blocked = oldestWait(failures[0], now), true
	}

	if len(t.global) >= throttleGlobalLimit {
		globalWait := oldestWait(t.global[0], now)

		if !blocked || globalWait > wait {
			wait = globalWait
		}

		blocked = true
	}

	if !blocked {
		return 0, false
	}

	return waitSeconds(wait), true
}

// Fail records one failed login of ip. A blocked attempt is not a failure, and
// a successful login clears nothing (A-8).
func (t *Throttle) Fail(ip netip.Addr) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.clk.Now()
	t.prune(now)

	t.perIP[ip] = append(t.perIP[ip], now)
	t.global = append(t.global, now)
}

// prune drops the failures that left the window. It runs on every call, so the
// maps hold at most the window's worth of entries (A-8).
func (t *Throttle) prune(now time.Time) {
	cutoff := now.Add(-throttleWindow)

	kept := t.global[:0]

	for _, at := range t.global {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}

	t.global = kept

	for ip, failures := range t.perIP {
		kept := failures[:0]

		for _, at := range failures {
			if at.After(cutoff) {
				kept = append(kept, at)
			}
		}

		if len(kept) == 0 {
			delete(t.perIP, ip)

			continue
		}

		t.perIP[ip] = kept
	}
}

// oldestWait is the time left until the oldest counted failure leaves the
// window; after it the count is below its limit again.
func oldestWait(oldest, now time.Time) time.Duration {
	return oldest.Add(throttleWindow).Sub(now)
}

// waitSeconds rounds wait up to whole seconds, at least one, as Retry-After and
// retryAfterSeconds report it (A-8).
func waitSeconds(wait time.Duration) int32 {
	seconds := int32(math.Ceil(wait.Seconds()))
	if seconds < 1 {
		seconds = 1
	}

	return seconds
}
