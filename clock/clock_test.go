package clock

import (
	"testing"
	"time"
)

func TestSystemClock(t *testing.T) {
	t.Run("Now returns current time", func(t *testing.T) {
		c := New()
		before := time.Now()
		now := c.Now()
		after := time.Now()

		if now.Before(before) || now.After(after) {
			t.Error("Now() should return time between before and after checks")
		}
	})

	t.Run("Since returns elapsed duration", func(t *testing.T) {
		c := New()
		past := time.Now().Add(-1 * time.Second)
		elapsed := c.Since(past)

		if elapsed < 1*time.Second {
			t.Errorf("Since() should return at least 1 second, got %v", elapsed)
		}
	})

	t.Run("Until returns duration until future", func(t *testing.T) {
		c := New()
		future := time.Now().Add(1 * time.Hour)
		until := c.Until(future)

		if until < 59*time.Minute || until > 61*time.Minute {
			t.Errorf("Until() should return ~1 hour, got %v", until)
		}
	})

	t.Run("Sleep pauses execution", func(t *testing.T) {
		c := New()
		before := time.Now()
		c.Sleep(10 * time.Millisecond)
		elapsed := time.Since(before)

		if elapsed < 10*time.Millisecond {
			t.Errorf("Sleep should pause for at least 10ms, paused for %v", elapsed)
		}
	})

	t.Run("After returns channel that fires", func(t *testing.T) {
		c := New()
		ch := c.After(10 * time.Millisecond)

		select {
		case <-ch:
		case <-time.After(1 * time.Second):
			t.Error("After channel should fire within 1 second")
		}
	})

	t.Run("NewTicker returns Ticker", func(t *testing.T) {
		c := New()
		ticker := c.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		if ticker == nil {
			t.Error("NewTicker should return non-nil Ticker")
		}

		select {
		case <-ticker.C():
		case <-time.After(1 * time.Second):
			t.Error("Ticker should tick within 1 second")
		}
	})

	t.Run("NewTimer returns Timer", func(t *testing.T) {
		c := New()
		timer := c.NewTimer(10 * time.Millisecond)

		if timer == nil {
			t.Error("NewTimer should return non-nil Timer")
		}

		select {
		case <-timer.C():
		case <-time.After(1 * time.Second):
			t.Error("Timer should fire within 1 second")
		}
	})
}

func TestSystemTicker(t *testing.T) {
	t.Run("C returns channel", func(t *testing.T) {
		c := New()
		ticker := c.NewTicker(1 * time.Second)
		defer ticker.Stop()

		if ticker.C() == nil {
			t.Error("C() should return non-nil channel")
		}
	})

	t.Run("Stop prevents further ticks", func(t *testing.T) {
		c := New()
		ticker := c.NewTicker(10 * time.Millisecond)
		ticker.Stop()

		select {
		case <-ticker.C():
			t.Error("stopped ticker should not tick")
		case <-time.After(50 * time.Millisecond):
		}
	})

	t.Run("Reset changes interval", func(t *testing.T) {
		c := New()
		ticker := c.NewTicker(1 * time.Second)
		defer ticker.Stop()

		ticker.Reset(10 * time.Millisecond)

		select {
		case <-ticker.C():
		case <-time.After(100 * time.Millisecond):
			t.Error("reset ticker should tick within 100ms")
		}
	})
}

func TestSystemTimer(t *testing.T) {
	t.Run("C returns channel", func(t *testing.T) {
		c := New()
		timer := c.NewTimer(1 * time.Second)
		defer timer.Stop()

		if timer.C() == nil {
			t.Error("C() should return non-nil channel")
		}
	})

	t.Run("Stop prevents firing", func(t *testing.T) {
		c := New()
		timer := c.NewTimer(50 * time.Millisecond)
		timer.Stop()

		select {
		case <-timer.C():
			t.Error("stopped timer should not fire")
		case <-time.After(100 * time.Millisecond):
		}
	})

	t.Run("Stop returns true if timer was active", func(t *testing.T) {
		c := New()
		timer := c.NewTimer(1 * time.Second)
		result := timer.Stop()

		if !result {
			t.Error("Stop() should return true for active timer")
		}
	})

	t.Run("Reset restarts timer", func(t *testing.T) {
		c := New()
		timer := c.NewTimer(1 * time.Second)
		timer.Stop()
		timer.Reset(10 * time.Millisecond)

		select {
		case <-timer.C():
		case <-time.After(100 * time.Millisecond):
			t.Error("reset timer should fire within 100ms")
		}
	})
}
