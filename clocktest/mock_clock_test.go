package clocktest

import (
	"testing"
	"time"
)

func TestNewMockClock(t *testing.T) {
	t.Run("creates clock with specified time", func(t *testing.T) {
		expected := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
		c := NewMockClock(expected)

		if !c.Now().Equal(expected) {
			t.Errorf("expected %v, got %v", expected, c.Now())
		}
	})

	t.Run("initializes empty sleeps slice", func(t *testing.T) {
		c := NewMockClock(time.Now())
		if len(c.GetSleeps()) != 0 {
			t.Error("should have no recorded sleeps")
		}
	})

	t.Run("initializes empty tickers slice", func(t *testing.T) {
		c := NewMockClock(time.Now())
		if len(c.GetTickers()) != 0 {
			t.Error("should have no tickers")
		}
	})

	t.Run("initializes empty timers slice", func(t *testing.T) {
		c := NewMockClock(time.Now())
		if len(c.GetTimers()) != 0 {
			t.Error("should have no timers")
		}
	})
}

func TestMockClockNow(t *testing.T) {
	t.Run("returns set time", func(t *testing.T) {
		expected := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		c := NewMockClock(expected)

		if !c.Now().Equal(expected) {
			t.Errorf("expected %v, got %v", expected, c.Now())
		}
	})

	t.Run("returns same time on multiple calls", func(t *testing.T) {
		expected := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		c := NewMockClock(expected)

		now1 := c.Now()
		now2 := c.Now()

		if !now1.Equal(now2) {
			t.Errorf("Now() should return same time, got %v and %v", now1, now2)
		}
	})
}

func TestMockClockSince(t *testing.T) {
	t.Run("returns elapsed duration", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		past := now.Add(-1 * time.Hour)
		c := NewMockClock(now)

		elapsed := c.Since(past)
		if elapsed != 1*time.Hour {
			t.Errorf("expected 1 hour, got %v", elapsed)
		}
	})

	t.Run("returns negative for future time", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		future := now.Add(1 * time.Hour)
		c := NewMockClock(now)

		elapsed := c.Since(future)
		if elapsed != -1*time.Hour {
			t.Errorf("expected -1 hour, got %v", elapsed)
		}
	})
}

func TestMockClockUntil(t *testing.T) {
	t.Run("returns duration until future", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		future := now.Add(1 * time.Hour)
		c := NewMockClock(now)

		until := c.Until(future)
		if until != 1*time.Hour {
			t.Errorf("expected 1 hour, got %v", until)
		}
	})

	t.Run("returns negative for past time", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		past := now.Add(-1 * time.Hour)
		c := NewMockClock(now)

		until := c.Until(past)
		if until != -1*time.Hour {
			t.Errorf("expected -1 hour, got %v", until)
		}
	})
}

func TestMockClockSleep(t *testing.T) {
	t.Run("records sleep duration", func(t *testing.T) {
		c := NewMockClock(time.Now())
		c.Sleep(5 * time.Second)

		sleeps := c.GetSleeps()
		if len(sleeps) != 1 {
			t.Fatalf("expected 1 sleep, got %d", len(sleeps))
		}
		if sleeps[0] != 5*time.Second {
			t.Errorf("expected 5s, got %v", sleeps[0])
		}
	})

	t.Run("records multiple sleeps", func(t *testing.T) {
		c := NewMockClock(time.Now())
		c.Sleep(1 * time.Second)
		c.Sleep(2 * time.Second)
		c.Sleep(3 * time.Second)

		sleeps := c.GetSleeps()
		if len(sleeps) != 3 {
			t.Fatalf("expected 3 sleeps, got %d", len(sleeps))
		}
	})

	t.Run("returns immediately without blocking", func(t *testing.T) {
		c := NewMockClock(time.Now())
		before := time.Now()
		c.Sleep(10 * time.Hour)
		elapsed := time.Since(before)

		if elapsed > 1*time.Second {
			t.Error("mock Sleep should return immediately")
		}
	})

	t.Run("SleepCount returns correct count", func(t *testing.T) {
		c := NewMockClock(time.Now())
		c.Sleep(1 * time.Second)
		c.Sleep(2 * time.Second)

		if c.SleepCount() != 2 {
			t.Errorf("expected 2, got %d", c.SleepCount())
		}
	})
}

func TestMockClockAfter(t *testing.T) {
	t.Run("returns channel with time", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		c := NewMockClock(now)

		ch := c.After(1 * time.Hour)

		select {
		case received := <-ch:
			expected := now.Add(1 * time.Hour)
			if !received.Equal(expected) {
				t.Errorf("expected %v, got %v", expected, received)
			}
		default:
			t.Error("channel should have value immediately")
		}
	})
}

func TestMockClockSetTime(t *testing.T) {
	t.Run("changes current time", func(t *testing.T) {
		initial := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		c := NewMockClock(initial)

		newTime := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
		c.SetTime(newTime)

		if !c.Now().Equal(newTime) {
			t.Errorf("expected %v, got %v", newTime, c.Now())
		}
	})
}

func TestMockClockAdvance(t *testing.T) {
	t.Run("advances time by duration", func(t *testing.T) {
		initial := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		c := NewMockClock(initial)

		c.Advance(1 * time.Hour)
		expected := initial.Add(1 * time.Hour)

		if !c.Now().Equal(expected) {
			t.Errorf("expected %v, got %v", expected, c.Now())
		}
	})

	t.Run("can advance multiple times", func(t *testing.T) {
		initial := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		c := NewMockClock(initial)

		c.Advance(1 * time.Hour)
		c.Advance(30 * time.Minute)

		expected := initial.Add(1*time.Hour + 30*time.Minute)
		if !c.Now().Equal(expected) {
			t.Errorf("expected %v, got %v", expected, c.Now())
		}
	})

	t.Run("can advance backwards with negative duration", func(t *testing.T) {
		initial := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
		c := NewMockClock(initial)

		c.Advance(-1 * time.Hour)
		expected := initial.Add(-1 * time.Hour)

		if !c.Now().Equal(expected) {
			t.Errorf("expected %v, got %v", expected, c.Now())
		}
	})
}

func TestMockClockNewTicker(t *testing.T) {
	t.Run("creates MockTicker", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second)

		if ticker == nil {
			t.Error("NewTicker should return non-nil ticker")
		}
	})

	t.Run("records ticker in clock", func(t *testing.T) {
		c := NewMockClock(time.Now())
		c.NewTicker(1 * time.Second)

		if len(c.GetTickers()) != 1 {
			t.Errorf("expected 1 ticker, got %d", len(c.GetTickers()))
		}
	})

	t.Run("returns MockTicker type", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second)

		if _, ok := ticker.(*MockTicker); !ok {
			t.Error("should return *MockTicker")
		}
	})
}

func TestMockClockNewTimer(t *testing.T) {
	t.Run("creates MockTimer", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second)

		if timer == nil {
			t.Error("NewTimer should return non-nil timer")
		}
	})

	t.Run("records timer in clock", func(t *testing.T) {
		c := NewMockClock(time.Now())
		c.NewTimer(1 * time.Second)

		if len(c.GetTimers()) != 1 {
			t.Errorf("expected 1 timer, got %d", len(c.GetTimers()))
		}
	})
}

func TestMockClockTick(t *testing.T) {
	t.Run("sends time to all active tickers", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		c := NewMockClock(now)

		ticker := c.NewTicker(1 * time.Second).(*MockTicker)
		c.Tick()

		select {
		case received := <-ticker.C():
			if !received.Equal(now) {
				t.Errorf("expected %v, got %v", now, received)
			}
		default:
			t.Error("ticker should have received time")
		}
	})

	t.Run("does not send to stopped tickers", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)
		ticker.Stop()

		c.Tick()

		select {
		case <-ticker.C():
			t.Error("stopped ticker should not receive")
		default:
		}
	})
}

func TestMockClockFire(t *testing.T) {
	t.Run("sends time to all active timers", func(t *testing.T) {
		now := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		c := NewMockClock(now)

		timer := c.NewTimer(1 * time.Second).(*MockTimer)
		c.Fire()

		select {
		case received := <-timer.C():
			if !received.Equal(now) {
				t.Errorf("expected %v, got %v", now, received)
			}
		default:
			t.Error("timer should have received time")
		}
	})

	t.Run("does not send to stopped timers", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)
		timer.Stop()

		c.Fire()

		select {
		case <-timer.C():
			t.Error("stopped timer should not receive")
		default:
		}
	})
}

func TestMockTicker(t *testing.T) {
	t.Run("C returns channel", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)

		if ticker.C() == nil {
			t.Error("C() should return non-nil channel")
		}
	})

	t.Run("Stop marks ticker as stopped", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)

		ticker.Stop()

		if !ticker.IsStopped() {
			t.Error("ticker should be stopped")
		}
	})

	t.Run("Reset clears stopped state", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)
		ticker.Stop()

		ticker.Reset(500 * time.Millisecond)

		if ticker.IsStopped() {
			t.Error("ticker should not be stopped after reset")
		}
	})

	t.Run("Reset updates duration", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)

		ticker.Reset(500 * time.Millisecond)

		if ticker.Duration() != 500*time.Millisecond {
			t.Errorf("expected 500ms, got %v", ticker.Duration())
		}
	})

	t.Run("Duration returns set duration", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(2 * time.Second).(*MockTicker)

		if ticker.Duration() != 2*time.Second {
			t.Errorf("expected 2s, got %v", ticker.Duration())
		}
	})

	t.Run("Send sends time on channel", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)

		expected := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		ticker.Send(expected)

		select {
		case received := <-ticker.C():
			if !received.Equal(expected) {
				t.Errorf("expected %v, got %v", expected, received)
			}
		default:
			t.Error("should have received time")
		}
	})
}

func TestMockTimer(t *testing.T) {
	t.Run("C returns channel", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)

		if timer.C() == nil {
			t.Error("C() should return non-nil channel")
		}
	})

	t.Run("Stop marks timer as stopped", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)

		timer.Stop()

		if !timer.IsStopped() {
			t.Error("timer should be stopped")
		}
	})

	t.Run("Stop returns true when timer was active", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)

		result := timer.Stop()

		if !result {
			t.Error("Stop should return true for active timer")
		}
	})

	t.Run("Stop returns false when timer was already stopped", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)
		timer.Stop()

		result := timer.Stop()

		if result {
			t.Error("Stop should return false for already stopped timer")
		}
	})

	t.Run("Reset clears stopped state", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)
		timer.Stop()

		timer.Reset(500 * time.Millisecond)

		if timer.IsStopped() {
			t.Error("timer should not be stopped after reset")
		}
	})

	t.Run("Reset updates duration", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)

		timer.Reset(500 * time.Millisecond)

		if timer.Duration() != 500*time.Millisecond {
			t.Errorf("expected 500ms, got %v", timer.Duration())
		}
	})

	t.Run("Reset returns true when timer was active", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)

		result := timer.Reset(500 * time.Millisecond)

		if !result {
			t.Error("Reset should return true for active timer")
		}
	})

	t.Run("Duration returns set duration", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(3 * time.Second).(*MockTimer)

		if timer.Duration() != 3*time.Second {
			t.Errorf("expected 3s, got %v", timer.Duration())
		}
	})

	t.Run("Send sends time on channel", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)

		expected := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
		timer.Send(expected)

		select {
		case received := <-timer.C():
			if !received.Equal(expected) {
				t.Errorf("expected %v, got %v", expected, received)
			}
		default:
			t.Error("should have received time")
		}
	})
}

func TestConcurrentAccess(t *testing.T) {
	t.Run("MockClock is thread-safe", func(t *testing.T) {
		c := NewMockClock(time.Now())
		done := make(chan bool)

		for i := 0; i < 10; i++ {
			go func() {
				for j := 0; j < 100; j++ {
					c.Now()
					c.Advance(1 * time.Millisecond)
					c.Sleep(1 * time.Millisecond)
					c.NewTicker(1 * time.Millisecond)
					c.NewTimer(1 * time.Millisecond)
					c.GetSleeps()
					c.GetTickers()
					c.GetTimers()
				}
				done <- true
			}()
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})

	t.Run("MockTicker is thread-safe", func(t *testing.T) {
		c := NewMockClock(time.Now())
		ticker := c.NewTicker(1 * time.Second).(*MockTicker)
		done := make(chan bool)

		for i := 0; i < 10; i++ {
			go func() {
				for j := 0; j < 100; j++ {
					ticker.IsStopped()
					ticker.Duration()
					ticker.Reset(1 * time.Millisecond)
				}
				done <- true
			}()
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})

	t.Run("MockTimer is thread-safe", func(t *testing.T) {
		c := NewMockClock(time.Now())
		timer := c.NewTimer(1 * time.Second).(*MockTimer)
		done := make(chan bool)

		for i := 0; i < 10; i++ {
			go func() {
				for j := 0; j < 100; j++ {
					timer.IsStopped()
					timer.Duration()
					timer.Reset(1 * time.Millisecond)
				}
				done <- true
			}()
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})
}
