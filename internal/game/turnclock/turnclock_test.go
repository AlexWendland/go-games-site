package turnclock

import (
	"slices"
	"testing"
	"time"
)

// fakeScheduler records timer calls instead of starting real timers.
type fakeScheduler struct {
	scheduled []string
	cancelled []string
}

func (f *fakeScheduler) Schedule(eventID string, _ time.Duration) {
	f.scheduled = append(f.scheduled, eventID)
}

func (f *fakeScheduler) Cancel(eventID string) { f.cancelled = append(f.cancelled, eventID) }

func TestClock(t *testing.T) {
	tests := []struct {
		name          string
		actions       []string
		wantScheduled []string
		wantCancelled []string
		wantStale     string
		wantDeadline  bool
	}{
		{name: "first turn", actions: []string{"start"},
			wantScheduled: []string{"turn-1"}, wantCancelled: []string{"turn-0"}, wantStale: "turn-0", wantDeadline: true},
		{name: "each turn replaces the last", actions: []string{"start", "start"},
			wantScheduled: []string{"turn-1", "turn-2"}, wantCancelled: []string{"turn-0", "turn-1"}, wantStale: "turn-1", wantDeadline: true},
		{name: "stop ends the turn without another", actions: []string{"start", "stop"},
			wantScheduled: []string{"turn-1"}, wantCancelled: []string{"turn-0", "turn-1"}, wantStale: "turn-1", wantDeadline: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			scheduler := &fakeScheduler{}
			clock := Clock{}
			clock.Attach(scheduler)

			for _, action := range tc.actions {
				if action == "start" {
					clock.StartTurn(30 * time.Second)
				} else {
					clock.Stop()
				}
			}

			if !slices.Equal(scheduler.scheduled, tc.wantScheduled) {
				t.Errorf("scheduled = %v, want %v", scheduler.scheduled, tc.wantScheduled)
			}
			if !slices.Equal(scheduler.cancelled, tc.wantCancelled) {
				t.Errorf("cancelled = %v, want %v", scheduler.cancelled, tc.wantCancelled)
			}
			if clock.IsCurrentTurn(tc.wantStale) {
				t.Errorf("IsCurrentTurn(%s) = true, want the ended turn to be stale", tc.wantStale)
			}
			if hasDeadline := clock.DeadlineUnix() >= time.Now().Unix()+29; hasDeadline != tc.wantDeadline {
				t.Errorf("deadline = %d, want a deadline about 30s away: %v", clock.DeadlineUnix(), tc.wantDeadline)
			}
		})
	}
}

func TestIsCurrentTurnRejectsStaleAndUnattached(t *testing.T) {
	tests := []struct {
		name     string
		attached bool
		eventID  string
		want     bool
	}{
		{name: "timer from an earlier turn", attached: true, eventID: "turn-1", want: false},
		{name: "timer from the current turn", attached: true, eventID: "turn-2", want: true},
		{name: "clock never attached", attached: false, eventID: "turn-0", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := Clock{}
			if tc.attached {
				clock.Attach(&fakeScheduler{})
				clock.StartTurn(time.Second)
				clock.StartTurn(time.Second)
			}

			got := clock.IsCurrentTurn(tc.eventID)

			if got != tc.want {
				t.Errorf("IsCurrentTurn(%s) = %v, want %v", tc.eventID, got, tc.want)
			}
		})
	}
}

func TestUnattachedClockSetsNoTimers(t *testing.T) {
	clock := Clock{}

	clock.StartTurn(30 * time.Second)

	if clock.DeadlineUnix() != 0 {
		t.Errorf("deadline = %d, want 0 before the clock is attached", clock.DeadlineUnix())
	}
}
