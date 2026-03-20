package clocktest

import (
	"testing"
	"time"
)

func TestMockClockTracksTime(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	clk := NewMockClock(start)
	if got := clk.Now(); !got.Equal(start) {
		t.Fatalf("Now = %v, want %v", got, start)
	}
	clk.Advance(2 * time.Second)
	if got := clk.Now(); !got.Equal(start.Add(2 * time.Second)) {
		t.Fatalf("Now after Advance = %v", got)
	}
}

func TestMockClockSleepAndAfter(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	clk := NewMockClock(start)
	clk.Sleep(5 * time.Second)
	if got := clk.SleepCount(); got != 1 {
		t.Fatalf("SleepCount = %d, want 1", got)
	}
	select {
	case got := <-clk.After(3 * time.Second):
		want := start.Add(3 * time.Second)
		if !got.Equal(want) {
			t.Fatalf("After = %v, want %v", got, want)
		}
	default:
		t.Fatal("expected After channel to receive immediately")
	}
}

func TestMockClockTickAndFire(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	clk := NewMockClock(start)
	ticker := clk.NewTicker(time.Second)
	timer := clk.NewTimer(time.Second)
	clk.Tick()
	clk.Fire()
	select {
	case got := <-ticker.C():
		if !got.Equal(start) {
			t.Fatalf("ticker C = %v, want %v", got, start)
		}
	default:
		t.Fatal("expected ticker event")
	}
	select {
	case got := <-timer.C():
		if !got.Equal(start) {
			t.Fatalf("timer C = %v, want %v", got, start)
		}
	default:
		t.Fatal("expected timer event")
	}
}
