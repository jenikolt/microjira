// Package clock is the one time source of microjira (A-9): every other package
// reads time through Clock, and tests use Fake.
package clock

import (
	"sync"
	"time"
)

// Clock is the time source of the Instance.
type Clock interface {
	Now() time.Time
}

// Real is the production Clock; it holds the only time.Now call in the repo (A-9).
type Real struct{}

var _ Clock = Real{}

// Now returns the current time.
func (Real) Now() time.Time {
	return time.Now()
}

// Fake is a Clock that a test moves by hand.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

var _ Clock = (*Fake)(nil)

// NewFake returns a Fake that starts at t.
func NewFake(t time.Time) *Fake {
	return &Fake{now: t}
}

// Now returns the Fake's current time.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.now
}

// Set moves the Fake to t.
func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.now = t
}

// Advance moves the Fake forward by d.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.now = f.now.Add(d)
}
