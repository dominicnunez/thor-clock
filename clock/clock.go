// Package clock provides time abstraction for testability.
// Use Clock interface in production code and clocktest.MockClock for testing.
package clock

import (
	"time"
)

// Clock provides an interface for time operations, allowing for deterministic testing.
type Clock interface {
	// Now returns the current time.
	Now() time.Time

	// Since returns the time elapsed since t.
	Since(t time.Time) time.Duration

	// Until returns the duration until t.
	Until(t time.Time) time.Duration

	// Sleep pauses the current goroutine for at least the duration d.
	Sleep(d time.Duration)

	// After waits for the duration to elapse and then sends the current time on the returned channel.
	After(d time.Duration) <-chan time.Time

	// NewTicker returns a new Ticker containing a channel that will send the time at intervals.
	NewTicker(d time.Duration) Ticker

	// NewTimer creates a new Timer that will send the current time on its channel after at least duration d.
	NewTimer(d time.Duration) Timer
}

// Ticker is an interface wrapping time.Ticker for testability.
type Ticker interface {
	C() <-chan time.Time
	Stop()
	Reset(d time.Duration)
}

// Timer is an interface wrapping time.Timer for testability.
type Timer interface {
	C() <-chan time.Time
	Stop() bool
	Reset(d time.Duration) bool
}

// SystemClock implements Clock using the real system time.
type SystemClock struct{}

// New returns a new SystemClock instance.
func New() *SystemClock {
	return &SystemClock{}
}

// Now returns the current time.
func (c *SystemClock) Now() time.Time {
	return time.Now()
}

// Since returns the time elapsed since t.
func (c *SystemClock) Since(t time.Time) time.Duration {
	return time.Since(t)
}

// Until returns the duration until t.
func (c *SystemClock) Until(t time.Time) time.Duration {
	return time.Until(t)
}

// Sleep pauses the current goroutine for at least the duration d.
func (c *SystemClock) Sleep(d time.Duration) {
	time.Sleep(d)
}

// After waits for the duration to elapse and then sends the current time on the returned channel.
func (c *SystemClock) After(d time.Duration) <-chan time.Time {
	return time.After(d)
}

// NewTicker returns a new Ticker containing a channel that will send the time at intervals.
func (c *SystemClock) NewTicker(d time.Duration) Ticker {
	return &systemTicker{ticker: time.NewTicker(d)}
}

// NewTimer creates a new Timer that will send the current time on its channel after at least duration d.
func (c *SystemClock) NewTimer(d time.Duration) Timer {
	return &systemTimer{timer: time.NewTimer(d)}
}

// systemTicker wraps time.Ticker to implement Ticker interface.
type systemTicker struct {
	ticker *time.Ticker
}

func (t *systemTicker) C() <-chan time.Time {
	return t.ticker.C
}

func (t *systemTicker) Stop() {
	t.ticker.Stop()
}

func (t *systemTicker) Reset(d time.Duration) {
	t.ticker.Reset(d)
}

// systemTimer wraps time.Timer to implement Timer interface.
type systemTimer struct {
	timer *time.Timer
}

func (t *systemTimer) C() <-chan time.Time {
	return t.timer.C
}

func (t *systemTimer) Stop() bool {
	return t.timer.Stop()
}

func (t *systemTimer) Reset(d time.Duration) bool {
	return t.timer.Reset(d)
}

// Ensure interface compliance at compile time.
var (
	_ Clock  = (*SystemClock)(nil)
	_ Ticker = (*systemTicker)(nil)
	_ Timer  = (*systemTimer)(nil)
)
