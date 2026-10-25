package auth_test

import (
	"fmt"
	"net/netip"
	"testing"
	"time"

	"microjira/internal/auth"
	"microjira/internal/clock"
)

func addr(s string) netip.Addr { return netip.MustParseAddr(s) }

func TestThrottleTrusted(t *testing.T) {
	t.Run("trusted IP is never blocked by global failures", func(t *testing.T) {
		throttle := auth.NewThrottle(clock.NewFake(testNow))
		owner := addr("198.51.100.1")
		throttle.Trust(owner)

		for i := range 30 {
			throttle.Fail(addr(fmt.Sprintf("203.0.113.%d", i+1)))
		}

		if _, blocked := throttle.Blocked(owner); blocked {
			t.Fatal("trusted IP blocked by global limit")
		}

		if seconds, blocked := throttle.Blocked(addr("203.0.113.200")); !blocked || seconds != 900 {
			t.Fatalf("untrusted IP: blocked=%v seconds=%d, want true 900", blocked, seconds)
		}
	})

	t.Run("trusted failures are not recorded", func(t *testing.T) {
		throttle := auth.NewThrottle(clock.NewFake(testNow))
		owner := addr("198.51.100.1")
		throttle.Trust(owner)

		for range 10 {
			throttle.Fail(owner)
		}

		if _, blocked := throttle.Blocked(owner); blocked {
			t.Fatal("trusted IP blocked by own failures")
		}

		// 10 trusted failures must not count toward the global 30:
		// 29 untrusted ones leave everyone unblocked.
		for i := range 29 {
			throttle.Fail(addr(fmt.Sprintf("203.0.113.%d", i+1)))
		}

		if _, blocked := throttle.Blocked(addr("203.0.113.200")); blocked {
			t.Fatal("trusted failures counted globally")
		}
	})

	t.Run("untrusted rules unchanged", func(t *testing.T) {
		clk := clock.NewFake(testNow)
		throttle := auth.NewThrottle(clk)
		stranger := addr("203.0.113.9")

		for range 5 {
			throttle.Fail(stranger)
		}

		if _, blocked := throttle.Blocked(stranger); !blocked {
			t.Fatal("5 failures did not block")
		}

		clk.Advance(15*time.Minute + time.Second)

		if _, blocked := throttle.Blocked(stranger); blocked {
			t.Fatal("still blocked after the window")
		}
	})

	t.Run("trust clears failures", func(t *testing.T) {
		throttle := auth.NewThrottle(clock.NewFake(testNow))
		owner := addr("198.51.100.1")

		for range 4 {
			throttle.Fail(owner)
		}

		throttle.Trust(owner)

		// Evict the owner by 256 newer addresses; the 4 old failures must be gone,
		// so one more failure stays below the per-IP limit of 5.
		for i := range 256 {
			throttle.Trust(addr(fmt.Sprintf("10.1.%d.%d", i/256, i%256)))
		}

		throttle.Fail(owner)

		if _, blocked := throttle.Blocked(owner); blocked {
			t.Fatal("failures recorded before Trust survived")
		}
	})

	t.Run("trusted set evicts the oldest at 257", func(t *testing.T) {
		throttle := auth.NewThrottle(clock.NewFake(testNow))
		first := addr("10.0.0.0")

		for i := range 257 {
			throttle.Trust(addr(fmt.Sprintf("10.0.%d.%d", i/256, i%256)))
		}

		for range 5 {
			throttle.Fail(first)
		}

		if _, blocked := throttle.Blocked(first); !blocked {
			t.Fatal("oldest trusted address was not evicted")
		}

		last := addr("10.0.1.0")
		for range 5 {
			throttle.Fail(last)
		}

		if _, blocked := throttle.Blocked(last); blocked {
			t.Fatal("newest trusted address was evicted")
		}
	})
}
