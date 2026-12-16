package quantum

import (
	"errors"
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

var errContradiction = errors.New("contradiction")

func errGame(msg string) error {
	return fmt.Errorf("%s: %w", msg, domain.ErrUserError)
}

func isContradiction(err error) bool {
	return errors.Is(err, errContradiction)
}
