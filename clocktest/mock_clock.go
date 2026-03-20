// Package clocktest provides mock implementations of clock interfaces for testing.
package clocktest

import (
	"sync"
	"time"

	"github.com/dominicnunez/thor-clock/clock"
)

// MockClock is a mock implementation of Clock for testing.
// It allows precise control over time in tests.
type MockClock struct {
	mu      sync.RWMutex
	now     time.Time
	sleeps  []time.Duration
	tickers []*MockTicker
	timers  []*MockTimer
}

// NewMockClock creates a new MockClock set to the given time.
func NewMockClock(t time.Time) *MockClock {
	return &MockClock{
		now:     t,
		sleeps:  make([]time.Duration, 0),
		tickers: make([]*MockTicker, 0),
		timers:  make([]*MockTimer, 0),
	}
}

// Now returns the mock current time.
func (c *MockClock) Now() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.now
}

// Since returns the time elapsed since t.
func (c *MockClock) Since(t time.Time) time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.now.Sub(t)
}

// Until returns the duration until t.
func (c *MockClock) Until(t time.Time) time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return t.Sub(c.now)
}

// Sleep records the sleep duration but returns immediately.
func (c *MockClock) Sleep(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sleeps = append(c.sleeps, d)
}

// After returns a channel that immediately receives the current mock time.
func (c *MockClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch := make(chan time.Time, 1)
	// For mock purposes, send immediately
	ch <- c.now.Add(d)
	return ch
}

// NewTicker returns a new MockTicker.
func (c *MockClock) NewTicker(d time.Duration) clock.Ticker {
	c.mu.Lock()
	defer c.mu.Unlock()

	ticker := &MockTicker{
		ch:       make(chan time.Time, 1),
		duration: d,
		stopped:  false,
	}
	c.tickers = append(c.tickers, ticker)
	return ticker
}

// NewTimer creates a new MockTimer.
func (c *MockClock) NewTimer(d time.Duration) clock.Timer {
	c.mu.Lock()
	defer c.mu.Unlock()

	timer := &MockTimer{
		ch:       make(chan time.Time, 1),
		duration: d,
		stopped:  false,
	}
	c.timers = append(c.timers, timer)
	return timer
}

// SetTime sets the mock time to t.
func (c *MockClock) SetTime(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

// Advance advances the mock time by d.
func (c *MockClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// GetSleeps returns all recorded sleep durations.
func (c *MockClock) GetSleeps() []time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]time.Duration, len(c.sleeps))
	copy(result, c.sleeps)
	return result
}

// SleepCount returns the number of times Sleep was called.
func (c *MockClock) SleepCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.sleeps)
}

// GetTickers returns all created mock tickers.
func (c *MockClock) GetTickers() []*MockTicker {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]*MockTicker, len(c.tickers))
	copy(result, c.tickers)
	return result
}

// GetTimers returns all created mock timers.
func (c *MockClock) GetTimers() []*MockTimer {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]*MockTimer, len(c.timers))
	copy(result, c.timers)
	return result
}

// Tick sends the current time on all active tickers.
func (c *MockClock) Tick() {
	c.mu.RLock()
	now := c.now
	tickers := c.tickers
	c.mu.RUnlock()

	for _, ticker := range tickers {
		ticker.mu.RLock()
		stopped := ticker.stopped
		ticker.mu.RUnlock()
		if !stopped {
			select {
			case ticker.ch <- now:
			default:
				// Channel full, skip
			}
		}
	}
}

// Fire sends the current time on all active timers.
func (c *MockClock) Fire() {
	c.mu.RLock()
	now := c.now
	timers := c.timers
	c.mu.RUnlock()

	for _, timer := range timers {
		timer.mu.RLock()
		stopped := timer.stopped
		timer.mu.RUnlock()
		if !stopped {
			select {
			case timer.ch <- now:
			default:
				// Channel full, skip
			}
		}
	}
}

// MockTicker is a mock implementation of Ticker for testing.
type MockTicker struct {
	mu       sync.RWMutex
	ch       chan time.Time
	duration time.Duration
	stopped  bool
}

// C returns the ticker channel.
func (t *MockTicker) C() <-chan time.Time {
	return t.ch
}

// Stop stops the ticker.
func (t *MockTicker) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stopped = true
}

// Reset resets the ticker with a new duration.
func (t *MockTicker) Reset(d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.duration = d
	t.stopped = false
}

// IsStopped returns whether the ticker is stopped.
func (t *MockTicker) IsStopped() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.stopped
}

// Duration returns the current ticker duration.
func (t *MockTicker) Duration() time.Duration {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.duration
}

// Send sends a time value on the ticker channel (for testing).
func (t *MockTicker) Send(tm time.Time) {
	select {
	case t.ch <- tm:
	default:
		// Channel full, skip
	}
}

// MockTimer is a mock implementation of Timer for testing.
type MockTimer struct {
	mu       sync.RWMutex
	ch       chan time.Time
	duration time.Duration
	stopped  bool
}

// C returns the timer channel.
func (t *MockTimer) C() <-chan time.Time {
	return t.ch
}

// Stop stops the timer.
func (t *MockTimer) Stop() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	wasRunning := !t.stopped
	t.stopped = true
	return wasRunning
}

// Reset resets the timer with a new duration.
func (t *MockTimer) Reset(d time.Duration) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	wasRunning := !t.stopped
	t.duration = d
	t.stopped = false
	return wasRunning
}

// IsStopped returns whether the timer is stopped.
func (t *MockTimer) IsStopped() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.stopped
}

// Duration returns the current timer duration.
func (t *MockTimer) Duration() time.Duration {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.duration
}

// Send sends a time value on the timer channel (for testing).
func (t *MockTimer) Send(tm time.Time) {
	select {
	case t.ch <- tm:
	default:
		// Channel full, skip
	}
}

// Ensure interface compliance at compile time.
var (
	_ clock.Clock  = (*MockClock)(nil)
	_ clock.Ticker = (*MockTicker)(nil)
	_ clock.Timer  = (*MockTimer)(nil)
)
