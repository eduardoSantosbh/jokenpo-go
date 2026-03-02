package domain

import (
	"fmt"

	"github.com/eduardoSantosbh/jokenpo-go/pkg/apperrors"
)

type Referee interface {
	Judge(player, opponent Choice) (Result, error)
}

var winningRules = map[Choice]Choice{
	ChoicePedra:   ChoiceTesoura,
	ChoicePapel:   ChoicePedra,
	ChoiceTesoura: ChoicePapel,
}

type referee struct{}

func NewReferee() Referee {
	return &referee{}
}

var _ Referee = (*referee)(nil)

func (r *referee) Judge(player, opponent Choice) (Result, error) {
	if !player.IsValid() || !opponent.IsValid() {
		return "", fmt.Errorf("%w: received '%s' vs '%s'", apperrors.ErrInvalidChoice, player, opponent)
	}

	if player == opponent {
		return ResultEmpate, nil
	}

	if winningRules[player] == opponent {
		return ResultVitoria, nil
	}

	return ResultDerrota, nil
}
