package wizard

import (
	"errors"
	"slices"
)

// validateSaveState rejects saved games that would crash or stall the game if restored,
// such as a player missing from the hands or a phase the game does not know.
func validateSaveState(state saveState) error {
	if state.NumPlayers < minPlayers || state.NumPlayers > maxPlayers {
		return errors.New("number of players out of range")
	}
	if state.CurrentRound < 1 || state.CurrentRound > numRounds(state.NumPlayers)+1 {
		return errors.New("round out of range")
	}
	if state.TimePerMove < minTimePerMove || state.TimePerMove > maxTimePerMove {
		return errors.New("time per move out of range")
	}
	if !slices.Contains([]string{phaseBidding, phaseTrick, phaseRoundOver}, state.Phase) {
		return errors.New("unknown phase")
	}
	positions := []int{state.StartingPlayer, state.BiddingPlayer, state.BiddingStart, state.FirstTrickLeader}
	outOfRange := func(position int) bool { return !isPlayer(position, state.NumPlayers) }
	if slices.ContainsFunc(positions, outOfRange) {
		return errors.New("player position out of range")
	}
	if !hasEveryPlayer(state.PlayerHands, state.NumPlayers) || !hasEveryPlayer(state.Bids, state.NumPlayers) {
		return errors.New("hands and bids must list every player")
	}
	if !onlyPlayers(state.ScoreSheet, state.NumPlayers) {
		return errors.New("score sheet lists an unknown player")
	}
	if state.Phase == phaseBidding && !everyHandHolds(state.PlayerHands, state.CurrentRound) {
		return errors.New("every hand must hold one card per round number while bidding")
	}
	return validateCurrentTrick(state)
}

func validateCurrentTrick(state saveState) error {
	if state.Phase != phaseTrick {
		return nil
	}
	if !hasEveryPlayer(state.CurrentTrickCards, state.NumPlayers) {
		return errors.New("current trick must list every player")
	}
	if !isPlayer(state.TrickLeader, state.NumPlayers) || !isPlayer(state.TrickCurrent, state.NumPlayers) {
		return errors.New("trick position out of range")
	}
	return nil
}

func isPlayer(position, numPlayers int) bool {
	return position >= 0 && position < numPlayers
}

// hasEveryPlayer reports whether byPlayer has exactly one entry for each player position.
func hasEveryPlayer[V any](byPlayer map[int]V, numPlayers int) bool {
	return len(byPlayer) == numPlayers && onlyPlayers(byPlayer, numPlayers)
}

func onlyPlayers[V any](byPlayer map[int]V, numPlayers int) bool {
	for position := range byPlayer {
		if !isPlayer(position, numPlayers) {
			return false
		}
	}
	return true
}

func everyHandHolds(hands map[int][]int, cards int) bool {
	for _, hand := range hands {
		if len(hand) != cards {
			return false
		}
	}
	return true
}
