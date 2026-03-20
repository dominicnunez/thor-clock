package clock

import (
	"testing"
	"time"
)

func TestNewReturnsSystemClock(t *testing.T) {
	clk := New()
	if clk == nil {
		t.Fatal("expected non-nil clock")
	}
	if _, ok := interface{}(clk).(*SystemClock); !ok {
		t.Fatalf("expected *SystemClock, got %T", clk)
	}
}

func TestSystemClockNowAndSince(t *testing.T) {
	clk := New()
	start := clk.Now().Add(-10 * time.Millisecond)
	if got := clk.Since(start); got < 0 {
		t.Fatalf("expected non-negative duration, got %v", got)
	}
}

func TestSystemClockTickerAndTimer(t *testing.T) {
	clk := New()
	ticker := clk.NewTicker(time.Hour)
	timer := clk.NewTimer(time.Hour)
	if ticker == nil {
		t.Fatal("expected non-nil ticker")
	}
	if timer == nil {
		t.Fatal("expected non-nil timer")
	}
	ticker.Stop()
	if !timer.Stop() {
		t.Fatal("expected fresh timer to stop successfully")
	}
}
