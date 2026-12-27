package wizard

/*
Cards are represented by integers 0–59:
  - 0–12:  Red cards   (suit 0), value = card % 13
  - 13–25: Blue cards  (suit 1), value = card % 13
  - 26–38: Green cards (suit 2), value = card % 13
  - 39–51: Yellow cards(suit 3), value = card % 13
  - 52–55: Jester cards — lose to everything except another Jester
  - 56–59: Wizard cards — beat everything
*/

const (
	noCard      = -1
	noSuit      = -1
	numSuits    = 4
	cardsInSuit = 13
	jesterStart = 52
	wizardStart = 56
	totalCards  = 60
)

func cardHasSuit(card int) bool { return card >= 0 && card < jesterStart }
func isJester(card int) bool    { return card >= jesterStart && card < wizardStart }
func isWizard(card int) bool    { return card >= wizardStart }
func getCardSuit(card int) int {
	if !cardHasSuit(card) {
		return noSuit
	}
	return card / cardsInSuit
}
func getCardValue(card int) int {
	if !cardHasSuit(card) {
		return noSuit
	}
	return card % cardsInSuit
}
