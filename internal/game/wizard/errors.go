package wizard

import (
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func errGame(msg string) error {
	return fmt.Errorf("%s: %w", msg, domain.ErrUserError)
}
