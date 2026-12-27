// Package turnclock gives each turn of a game a time limit.
package turnclock

import (
	"fmt"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

// Clock times the turns of one game. When a turn runs out, the match's scheduler hands the
// turn's event ID back to the game's HandleTimedEvent, and the game decides what happens.
// The zero value is ready to use and sets no timers until Attach is called.
type Clock struct {
	scheduler    domain.EventScheduler
	turnNumber   int
	deadlineUnix int64
}

// Attach connects the clock to the match's scheduler, which happens once the game is running.
func (c *Clock) Attach(scheduler domain.EventScheduler) {
	c.scheduler = scheduler
}

// StartTurn ends the previous turn's timer and gives the next turn length to act.
func (c *Clock) StartTurn(length time.Duration) {
	if c.scheduler == nil {
		return
	}
	c.scheduler.Cancel(eventID(c.turnNumber))
	c.turnNumber++
	c.scheduler.Schedule(eventID(c.turnNumber), length)
	c.deadlineUnix = time.Now().Add(length).Unix()
}

// Stop ends the current turn's timer without starting another, for when the game is over.
// A timer from the stopped turn that has already fired is then treated as stale.
func (c *Clock) Stop() {
	if c.scheduler == nil {
		return
	}
	c.scheduler.Cancel(eventID(c.turnNumber))
	c.turnNumber++
	c.deadlineUnix = 0
}

// IsCurrentTurn reports whether a fired timer belongs to the turn in progress.
// Timers from turns that have already ended are stale and should be ignored.
func (c *Clock) IsCurrentTurn(firedEventID string) bool {
	return c.scheduler != nil && firedEventID == eventID(c.turnNumber)
}

// DeadlineUnix is when the current turn runs out, or 0 when no turn is being timed.
func (c *Clock) DeadlineUnix() int64 {
	return c.deadlineUnix
}

func eventID(turnNumber int) string {
	return fmt.Sprintf("turn-%d", turnNumber)
}
