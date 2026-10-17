// poller.go supervises the long polling of A-11: one poll session at a time,
// getMe before each of them, and the backoff schedule after every stop. The
// library retries on its own at 100 ms doubling to 5 s, so the session ends on
// every error the schedule has to own.
package telegram

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-telegram/bot"
)

// The backoff bounds of A-11 and the session length after which a counter
// starts over.
const (
	backoffUnauthorizedMax = 30 * time.Minute
	backoffNetworkMax      = 60 * time.Second
	pollSessionReset       = 60 * time.Second
	// backoffStepLimit keeps the shift below the range of time.Duration; the
	// cap of the schedule is reached far earlier.
	backoffStepLimit = 20
)

// pollErrorPrefix is the wrap the library adds around a failed getUpdates call
// (A-11): the one network signature the errors handler can see.
const pollErrorPrefix = "error get updates"

// stopReason is why a poll session ended (A-11).
type stopReason int

const (
	// stopUnauthorized is a 401: Telegram rejects the token.
	stopUnauthorized stopReason = iota
	// stopConflict is a 409: a webhook is set, or a second poller runs.
	stopConflict
	// stopNetwork is everything else that stopped the session.
	stopNetwork
)

// backoff is the wait schedule of A-11: one step counter per reason, so a token
// problem and a network problem do not share their progress.
type backoff struct {
	unauthorized int
	network      int
}

// next returns the wait before the next try and steps the counter of reason.
func (b *backoff) next(reason stopReason) time.Duration {
	unit, limit, step := time.Second, backoffNetworkMax, &b.network

	if reason == stopUnauthorized {
		unit, limit, step = time.Minute, backoffUnauthorizedMax, &b.unauthorized
	}

	wait := backoffWait(*step, unit, limit)
	*step++

	return wait
}

// reset forgets the progress of reason: the session before it ran long enough to
// count as a healthy one (A-11).
func (b *backoff) reset(reason stopReason) {
	if reason == stopUnauthorized {
		b.unauthorized = 0

		return
	}

	b.network = 0
}

// resetUnauthorized forgets the unauthorized progress after a successful getMe.
func (b *backoff) resetUnauthorized() {
	b.unauthorized = 0
}

// backoffWait is `unit * 2^step`, capped at limit.
func backoffWait(step int, unit, limit time.Duration) time.Duration {
	if step > backoffStepLimit {
		step = backoffStepLimit
	}

	wait := unit * time.Duration(1<<step)
	if wait > limit || wait <= 0 {
		return limit
	}

	return wait
}

// Run supervises the Bot until ctx ends (A-11). It never panics and never
// returns before ctx does. Without a Bot client it returns at once.
func (s *Service) Run(ctx context.Context) {
	if s.currentAPI() == nil {
		return
	}

	var schedule backoff

	for ctx.Err() == nil {
		err := s.refreshMe(ctx)
		if err != nil {
			reason := reasonForGetMe(err)
			if reason == stopUnauthorized {
				s.setRejected(true)
			}

			s.logger.WarnContext(ctx, "telegram: get me", "err", err)

			if !s.wait(ctx, schedule.next(reason)) {
				return
			}

			continue
		}

		schedule.resetUnauthorized()

		reason, elapsed, ok := s.poll(ctx)
		if !ok {
			return
		}

		if elapsed >= pollSessionReset {
			schedule.reset(reason)
		}

		if !s.wait(ctx, schedule.next(reason)) {
			return
		}
	}
}

// poll runs one poll session and reports why it ended. ok is false when the
// parent context ended instead.
func (s *Service) poll(ctx context.Context) (stopReason, time.Duration, bool) {
	pollCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	stops := make(chan stopReason, 1)

	s.mu.Lock()
	s.stopPoll = func(reason stopReason) {
		select {
		case stops <- reason:
		default:
		}

		cancel()
	}
	s.mu.Unlock()

	started := s.clock.Now()

	done := make(chan struct{})

	go func() {
		defer close(done)

		if api := s.currentAPI(); api != nil {
			api.Start(pollCtx)
		}
	}()

	select {
	case reason := <-stops:
		<-done
		s.clearStopPoll()

		return reason, s.clock.Now().Sub(started), true
	case <-done:
		s.clearStopPoll()

		// The client may have stopped because the session was cancelled just
		// before this branch was chosen; the reason wins when it is there.
		select {
		case reason := <-stops:
			return reason, s.clock.Now().Sub(started), true
		default:
			return 0, 0, false
		}
	}
}

// clearStopPoll lets the next session install its own stop function.
func (s *Service) clearStopPoll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stopPoll = nil
}

// OnPollError classifies one library error (A-11) and ends the running poll
// session, so Run applies the backoff schedule. A rate limit and an unknown
// error leave the session alone.
func (s *Service) OnPollError(err error) {
	reason, stop := classifyPollError(err)
	if !stop {
		s.logger.Warn("telegram: poll error", "err", err)

		return
	}

	if reason == stopUnauthorized {
		s.setRejected(true)
	}

	if reason == stopConflict {
		s.logger.Warn("telegram: a webhook is set or a second poller runs", "err", err)
	}

	s.mu.Lock()
	stopPoll := s.stopPoll
	s.mu.Unlock()

	if stopPoll == nil {
		return
	}

	stopPoll(reason)
}

// classifyPollError maps one error of the poll loop to a reason; stop is false
// for the errors that need no new session (A-11).
func classifyPollError(err error) (stopReason, bool) {
	switch {
	case errors.Is(err, bot.ErrorUnauthorized):
		return stopUnauthorized, true
	case errors.Is(err, bot.ErrorConflict):
		return stopConflict, true
	}

	var tooMany *bot.TooManyRequestsError
	if errors.As(err, &tooMany) {
		// The library already waits retry_after seconds (A-11).
		return 0, false
	}

	if strings.HasPrefix(err.Error(), pollErrorPrefix) {
		return stopNetwork, true
	}

	return 0, false
}

// reasonForGetMe maps a failed getMe to a reason: a 401 is the token, anything
// else is the network (A-11).
func reasonForGetMe(err error) stopReason {
	if errors.Is(err, bot.ErrorUnauthorized) {
		return stopUnauthorized
	}

	return stopNetwork
}

// wait sleeps for d through the injected sleep and reports whether the loop may
// continue (A-11).
func (s *Service) wait(ctx context.Context, d time.Duration) bool {
	return s.sleepNow(ctx, d) == nil
}
