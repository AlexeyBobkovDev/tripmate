// Package places_scheduler runs places imports periodically. It waits an
// interval between successful runs, backs off after failures and adds jitter
// so several deployments do not run at once. A guard rejects a run while the
// previous one is still in progress instead of queueing it.
package places_scheduler

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
)

// defaultMaxBackoff caps the delay after failed runs when Config.MaxBackoff
// is zero.
const defaultMaxBackoff = 30 * time.Minute

// ErrAlreadyRunning is returned when a run is requested while another one is
// still in progress.
var ErrAlreadyRunning = errors.New("an import is already running")

// Config controls the periodic runs.
type Config struct {
	// Jitter returns the extra delay added to a base delay. Nil adds none;
	// production uses it to spread runs of several deployments apart.
	Jitter func(base time.Duration) time.Duration
	// Interval is the pause between successful runs. Zero disables the
	// scheduler.
	Interval time.Duration
	// MaxBackoff caps the delay after failed runs. Zero uses 30 minutes.
	MaxBackoff time.Duration
}

// Job performs one import and returns its counters.
type Job func(ctx context.Context) (places_service.Stats, error)

// Scheduler runs a job periodically until its context is canceled. It never
// runs two imports at once: the guard rejects a second run instead of
// queueing it.
type Scheduler struct {
	job Job
	// Logf prints lifecycle lines; nil uses log.Printf.
	Logf func(format string, args ...any)
	// sleep waits between runs; nil uses a context-aware timer. Tests
	// replace it with a fake clock.
	sleep func(ctx context.Context, delay time.Duration) error
	// now measures the run duration; nil uses time.Now.
	now   func() time.Time
	cfg   Config
	guard sync.Mutex
}

// New returns a scheduler for job.
func New(cfg Config, job Job) *Scheduler {
	return &Scheduler{cfg: cfg, job: job}
}

// Run executes the job every interval until ctx is canceled, and returns nil
// on a normal shutdown. A failed run doubles the delay up to MaxBackoff; a
// successful one restores the interval.
func (s *Scheduler) Run(ctx context.Context) error {
	if s.cfg.Interval <= 0 {
		s.logf("scheduler: disabled")
		return nil
	}

	failures := 0
	delay := s.delay(failures)
	for {
		if err := s.wait(ctx, delay); err != nil {
			s.logf("scheduler: stopped")
			return nil //nolint:nilerr // a canceled context is a normal shutdown
		}

		started := s.currentTime()
		s.logf("scheduler: import started")
		stats, err := s.runOnce(ctx)
		elapsed := s.currentTime().Sub(started)

		if ctx.Err() != nil {
			s.logf("scheduler: stopped during an import after %s", elapsed.Round(time.Millisecond))
			return nil //nolint:nilerr // a canceled context is a normal shutdown
		}
		switch {
		case errors.Is(err, ErrAlreadyRunning):
			s.logf("scheduler: skipped, an import is already running")
		case err != nil:
			failures++
			s.logf("scheduler: import failed after %s: %v", elapsed.Round(time.Millisecond), err)
			s.logCounts(stats)
		default:
			failures = 0
			s.logf("scheduler: import finished in %s", elapsed.Round(time.Millisecond))
			s.logCounts(stats)
		}
		delay = s.delay(failures)
	}
}

// runOnce executes the job under the concurrency guard.
func (s *Scheduler) runOnce(ctx context.Context) (places_service.Stats, error) {
	if !s.guard.TryLock() {
		return places_service.Stats{}, ErrAlreadyRunning
	}
	defer s.guard.Unlock()
	return s.job(ctx)
}

// delay returns the wait before the next run: the interval doubled per
// failure, capped, plus jitter.
func (s *Scheduler) delay(failures int) time.Duration {
	base := s.cfg.Interval
	maxDelay := s.cfg.MaxBackoff
	if maxDelay <= 0 {
		maxDelay = defaultMaxBackoff
	}
	for range failures {
		if base >= maxDelay {
			break
		}
		base *= 2
	}
	if base > maxDelay {
		base = maxDelay
	}
	if s.cfg.Jitter != nil {
		base += s.cfg.Jitter(base)
	}
	return base
}

// wait sleeps for delay or until ctx is done.
func (s *Scheduler) wait(ctx context.Context, delay time.Duration) error {
	if s.sleep != nil {
		return s.sleep(ctx, delay)
	}
	return sleepContext(ctx, delay)
}

// currentTime returns the configured clock or time.Now.
func (s *Scheduler) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// logf prints one lifecycle line.
func (s *Scheduler) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

// logCounts prints the counters of one run.
func (s *Scheduler) logCounts(stats places_service.Stats) {
	s.logf(
		"scheduler: counts fetched=%d mapped=%d inserted=%d updated=%d skipped=%d failed=%d deactivated=%d",
		stats.Fetched, stats.Mapped, stats.Inserted, stats.Updated,
		stats.Skipped, stats.Failed, stats.Deactivated,
	)
}

// sleepContext waits for delay or until the context is done.
func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
