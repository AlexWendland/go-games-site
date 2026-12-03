package match

import (
	"encoding/json"
	"sync"
	"time"
)

type matchScheduler struct {
	inputChannel chan<- MatchAction
	done         <-chan struct{}
	timers       map[string]*time.Timer
	mu           sync.Mutex
}

func newMatchScheduler(inputChannel chan<- MatchAction, done <-chan struct{}) *matchScheduler {
	return &matchScheduler{
		inputChannel: inputChannel,
		done:         done,
		timers:       make(map[string]*time.Timer),
	}
}

func (s *matchScheduler) Schedule(eventID string, delay time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.timers[eventID]; ok {
		existing.Stop()
	}
	eventPayload, _ := json.Marshal(eventID)
	s.timers[eventID] = time.AfterFunc(delay, func() {
		select {
		case s.inputChannel <- MatchAction{ActionType: TimedEventAction, ActionPayload: eventPayload}:
		case <-s.done:
		}
	})
}

func (s *matchScheduler) Cancel(eventID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if timer, ok := s.timers[eventID]; ok {
		timer.Stop()
		delete(s.timers, eventID)
	}
}
