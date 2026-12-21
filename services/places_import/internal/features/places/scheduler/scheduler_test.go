package places_scheduler

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
)

// fakeClock records waits and cancels the run after a number of them, so
// tests never sleep.
type fakeClock struct {
	cancel      context.CancelFunc
	delays      []time.Duration
	cancelAfter int
}

func (c *fakeClock) sleep(ctx context.Context, delay time.Duration) error {
	c.delays = append(c.delays, delay)
	if c.cancelAfter > 0 && len(c.delays) >= c.cancelAfter {
		c.cancel()
		return context.Canceled
	}
	return nil
}

// newTestScheduler wires a scheduler with a fake clock and a silent logger.
func newTestScheduler(t *testing.T, cfg Config, job Job) (*Scheduler, *fakeClock, context.Context) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	clock := &fakeClock{cancel: cancel, cancelAfter: 3}
	scheduler := New(cfg, job)
	scheduler.sleep = clock.sleep
	scheduler.Logf = func(string, ...any) {}
	return scheduler, clock, ctx
}

func TestScheduler_RunsEveryIntervalWithJitter(t *testing.T) {
	t.Parallel()

	runs := 0
	scheduler, clock, ctx := newTestScheduler(t,
		Config{
			Interval: 10 * time.Minute,
			Jitter:   func(time.Duration) time.Duration { return time.Minute },
		},
		func(context.Context) (places_service.Stats, error) {
			runs++
			return places_service.Stats{}, nil
		})

	require.NoError(t, scheduler.Run(ctx))
	require.Equal(t, 2, runs)
	require.Equal(t, []time.Duration{
		11 * time.Minute, 11 * time.Minute, 11 * time.Minute,
	}, clock.delays)
}

func TestScheduler_BacksOffAfterFailures(t *testing.T) {
	t.Parallel()

	runs := 0
	scheduler, clock, ctx := newTestScheduler(t,
		Config{
			Interval:   10 * time.Minute,
			MaxBackoff: 25 * time.Minute,
			Jitter:     func(time.Duration) time.Duration { return time.Minute },
		},
		func(context.Context) (places_service.Stats, error) {
			runs++
			if runs <= 2 {
				return places_service.Stats{Failed: 1}, errors.New("overpass down")
			}
			return places_service.Stats{Inserted: 3}, nil
		})
	clock.cancelAfter = 5

	require.NoError(t, scheduler.Run(ctx))
	require.Equal(t, []time.Duration{
		11 * time.Minute, // first run
		21 * time.Minute, // after one failure
		26 * time.Minute, // after two failures, capped at 25m + jitter
		11 * time.Minute, // after a success
		11 * time.Minute, // after another success
	}, clock.delays)
}

func TestScheduler_DisabledRunsNothing(t *testing.T) {
	t.Parallel()

	called := false
	scheduler := New(Config{}, func(context.Context) (places_service.Stats, error) {
		called = true
		return places_service.Stats{}, nil
	})
	scheduler.Logf = func(string, ...any) {}
	require.NoError(t, scheduler.Run(context.Background()))
	require.False(t, called)
}

func TestScheduler_RejectsConcurrentRuns(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	release := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var once sync.Once
	scheduler := New(Config{Interval: time.Hour}, func(context.Context) (places_service.Stats, error) {
		once.Do(func() { close(started) })
		<-release
		return places_service.Stats{}, nil
	})
	scheduler.Logf = func(string, ...any) {}
	scheduler.sleep = func(context.Context, time.Duration) error { return nil }

	done := make(chan error)
	go func() { done <- scheduler.Run(ctx) }()
	<-started

	_, err := scheduler.runOnce(context.Background())
	require.ErrorIs(t, err, ErrAlreadyRunning)

	cancel()
	close(release)
	require.NoError(t, <-done)
}

func TestScheduler_ShutsDownGracefullyDuringARun(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	var finished atomic.Bool
	scheduler := New(Config{Interval: time.Hour}, func(ctx context.Context) (places_service.Stats, error) {
		close(started)
		<-ctx.Done()
		finished.Store(true)
		return places_service.Stats{}, ctx.Err()
	})
	scheduler.Logf = func(string, ...any) {}
	scheduler.sleep = func(context.Context, time.Duration) error { return nil }

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- scheduler.Run(ctx) }()

	<-started // the first run is now in flight
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err, "shutdown is a normal stop")
	case <-time.After(5 * time.Second):
		t.Fatal("the scheduler did not shut down")
	}
	require.True(t, finished.Load())
}
