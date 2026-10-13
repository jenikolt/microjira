package clock

import (
	"sync"
	"testing"
	"time"
)

func TestReal(t *testing.T) {
	var c Clock = Real{}

	first := c.Now()
	second := c.Now()

	if second.Before(first) {
		t.Fatalf("Real.Now went backwards: %v then %v", first, second)
	}
}

func TestFake(t *testing.T) {
	var (
		_ Clock = Real{}
		_ Clock = (*Fake)(nil)
	)

	t0 := time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)
	f := NewFake(t0)

	if got := f.Now(); !got.Equal(t0) {
		t.Fatalf("NewFake: got %v, want %v", got, t0)
	}

	f.Advance(90 * time.Second)
	if got, want := f.Now(), t0.Add(90*time.Second); !got.Equal(want) {
		t.Fatalf("after Advance(90s): got %v, want %v", got, want)
	}

	t1 := time.Date(2026, 10, 15, 9, 30, 0, 0, time.UTC)
	f.Set(t1)
	if got := f.Now(); !got.Equal(t1) {
		t.Fatalf("after Set: got %v, want %v", got, t1)
	}

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Advance(time.Second)
		}()
	}
	wg.Wait()

	if got, want := f.Now(), t1.Add(10*time.Second); !got.Equal(want) {
		t.Fatalf("after 10 concurrent Advance(1s): got %v, want %v", got, want)
	}
}
