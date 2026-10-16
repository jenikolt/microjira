package telegram

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/go-telegram/bot"
)

// TestBackoff proves AC-8: the two schedules of A-11, and the two resets.
func TestBackoff(t *testing.T) {
	t.Run("unauthorized", func(t *testing.T) {
		var schedule backoff

		want := []time.Duration{
			time.Minute,
			2 * time.Minute,
			4 * time.Minute,
			8 * time.Minute,
			16 * time.Minute,
			30 * time.Minute,
			30 * time.Minute,
			30 * time.Minute,
		}

		for index, expected := range want {
			if got := schedule.next(stopUnauthorized); got != expected {
				t.Fatalf("wait %d: got %v, want %v", index, got, expected)
			}
		}

		// A successful getMe starts the counter over.
		schedule.resetUnauthorized()

		if got := schedule.next(stopUnauthorized); got != time.Minute {
			t.Fatalf("wait after a successful getMe: got %v, want 1m", got)
		}
	})

	t.Run("network and conflict share the counter", func(t *testing.T) {
		var schedule backoff

		reasons := []stopReason{stopNetwork, stopConflict, stopNetwork, stopConflict, stopNetwork, stopConflict, stopNetwork, stopConflict}
		want := []time.Duration{
			time.Second,
			2 * time.Second,
			4 * time.Second,
			8 * time.Second,
			16 * time.Second,
			32 * time.Second,
			60 * time.Second,
			60 * time.Second,
		}

		for index, expected := range want {
			if got := schedule.next(reasons[index]); got != expected {
				t.Fatalf("wait %d: got %v, want %v", index, got, expected)
			}
		}

		// The token counter is untouched by the network one.
		if got := schedule.next(stopUnauthorized); got != time.Minute {
			t.Fatalf("first unauthorized wait: got %v, want 1m", got)
		}
	})

	t.Run("a long session resets its counter", func(t *testing.T) {
		var schedule backoff

		schedule.next(stopNetwork)
		schedule.next(stopNetwork)
		schedule.reset(stopNetwork)

		if got := schedule.next(stopNetwork); got != time.Second {
			t.Fatalf("wait after a long session: got %v, want 1s", got)
		}

		schedule.next(stopUnauthorized)
		schedule.reset(stopUnauthorized)

		if got := schedule.next(stopUnauthorized); got != time.Minute {
			t.Fatalf("wait after a long unauthorized session: got %v, want 1m", got)
		}
	})
}

// waitFor polls condition until it holds, and fails the test when it never does.
func waitFor(t *testing.T, condition func() bool) {
	t.Helper()

	for attempt := 0; attempt < 5000; attempt++ {
		if condition() {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatal("the condition never became true")
}

// TestRunSupervisor proves AC-9.
func TestRunSupervisor(t *testing.T) {
	t.Run("a rejected token then a good one", func(t *testing.T) {
		fixture := newTestService(t, true)
		recorder := &sleepRecorder{clk: fixture.clock}

		fixture.svc.SetSleep(func(ctx context.Context, d time.Duration) error {
			recorder.record(d)
			recorder.clk.Advance(d)

			return ctx.Err()
		})

		fixture.api.GetMeErr = fmt.Errorf("%w, %s", bot.ErrorUnauthorized, "Unauthorized")

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})

		go func() {
			defer close(done)

			fixture.svc.Run(ctx)
		}()

		t.Cleanup(func() {
			cancel()
			<-done
		})

		waitFor(t, func() bool { return fixture.api.GetMeCalls() >= 1 })
		waitFor(t, func() bool { return len(recorder.waits()) >= 1 })

		if got := recorder.waits()[0]; got != time.Minute {
			t.Fatalf("first wait: got %v, want 1m", got)
		}

		if got := fixture.status(t).State; got != StateTokenInvalid {
			t.Fatalf("state: got %q, want %q", got, StateTokenInvalid)
		}

		if starts := fixture.api.Starts(); starts != 0 {
			t.Fatalf("poll sessions while the token is rejected: got %d, want 0", starts)
		}

		// The token becomes good again: the supervisor polls.
		fixture.api.SetGetMeErr(nil)

		waitFor(t, func() bool { return fixture.api.Starts() >= 1 })

		status := fixture.status(t)
		if status.State == StateTokenInvalid {
			t.Fatal("state: still token_invalid after a successful getMe")
		}

		if status.BotUsername != testBotUsername {
			t.Fatalf("botUsername: got %q, want %q", status.BotUsername, testBotUsername)
		}
	})

	t.Run("a network error", func(t *testing.T) {
		fixture := newTestService(t, true)
		recorder := &sleepRecorder{clk: fixture.clock}

		fixture.svc.SetSleep(func(ctx context.Context, d time.Duration) error {
			recorder.record(d)
			recorder.clk.Advance(d)

			return ctx.Err()
		})

		fixture.api.GetMeErr = fmt.Errorf("%w", bot.ErrorBadRequest)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})

		go func() {
			defer close(done)

			fixture.svc.Run(ctx)
		}()

		t.Cleanup(func() {
			cancel()
			<-done
		})

		waitFor(t, func() bool { return len(recorder.waits()) >= 2 })

		if got := recorder.waits()[0]; got != time.Second {
			t.Fatalf("first wait: got %v, want 1s", got)
		}

		if got := recorder.waits()[1]; got != 2*time.Second {
			t.Fatalf("second wait: got %v, want 2s", got)
		}

		if got := fixture.status(t).State; got == StateTokenInvalid {
			t.Fatal("state: a network error is not a rejected token")
		}
	})

	t.Run("the context ends", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.svc.SetSleep(noWaitSleep(fixture.clock))

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})

		go func() {
			defer close(done)

			fixture.svc.Run(ctx)
		}()

		waitFor(t, func() bool { return fixture.api.Starts() >= 1 })

		cancel()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return after its context ended")
		}
	})

	t.Run("without a client", func(t *testing.T) {
		fixture := newTestService(t, true)
		fixture.svc.SetAPI(nil)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		done := make(chan struct{})

		go func() {
			defer close(done)

			fixture.svc.Run(ctx)
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return without a Bot client")
		}
	})
}

// TestOnPollError covers the classification of A-11, including the errors that
// leave the session alone.
func TestOnPollError(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		reason stopReason
		stop   bool
	}{
		{"unauthorized", fmt.Errorf("%w, %s", bot.ErrorUnauthorized, "Unauthorized"), stopUnauthorized, true},
		{"conflict", fmt.Errorf("%w, %s", bot.ErrorConflict, "Conflict: webhook is active"), stopConflict, true},
		{"network", fmt.Errorf("error get updates, %w", fmt.Errorf("dial tcp: timeout")), stopNetwork, true},
		{"rate limit", &bot.TooManyRequestsError{Message: "too many requests", RetryAfter: 12}, 0, false},
		{"unknown", fmt.Errorf("decode response result for method getUpdates"), 0, false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			reason, stop := classifyPollError(testCase.err)

			if stop != testCase.stop {
				t.Fatalf("stop: got %v, want %v", stop, testCase.stop)
			}

			if stop && reason != testCase.reason {
				t.Fatalf("reason: got %v, want %v", reason, testCase.reason)
			}
		})
	}

	t.Run("it ends the running session", func(t *testing.T) {
		fixture := newTestService(t, true)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		result := pollAsync(fixture.svc, ctx)

		waitFor(t, func() bool { return fixture.api.Starts() >= 1 })

		fixture.svc.OnPollError(fmt.Errorf("%w, %s", bot.ErrorUnauthorized, "Unauthorized"))

		select {
		case polled := <-result:
			if !polled.ok || polled.reason != stopUnauthorized {
				t.Fatalf("poll: got reason %v and ok %v, want unauthorized", polled.reason, polled.ok)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the poll session did not end")
		}

		if got := fixture.status(t).State; got != StateTokenInvalid {
			t.Fatalf("state: got %q, want %q", got, StateTokenInvalid)
		}
	})
}

// pollResult is what one poll session reported.
type pollResult struct {
	reason  stopReason
	elapsed time.Duration
	ok      bool
}

// pollAsync runs one poll session in the background and reports its result on
// the returned channel.
func pollAsync(svc *Service, ctx context.Context) <-chan pollResult {
	result := make(chan pollResult, 1)

	go func() {
		reason, elapsed, ok := svc.poll(ctx)
		result <- pollResult{reason: reason, elapsed: elapsed, ok: ok}
	}()

	return result
}
