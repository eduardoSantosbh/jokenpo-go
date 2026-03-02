package usecase

import (
	"context"
	"fmt"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/apperrors"
)

type playGame struct {
	referee domain.Referee
	random  RandomChoiceProvider
}

func NewPlayGame(ref domain.Referee, r RandomChoiceProvider) PlayGameUseCase {
	return &playGame{referee: ref, random: r}
}

var _ PlayGameUseCase = (*playGame)(nil)

func (uc *playGame) Execute(ctx context.Context, input PlayGameInput) (PlayGameOutput, error) {
	computerChoice, err := uc.random.RandomChoice(ctx)
	if err != nil {
		return PlayGameOutput{}, fmt.Errorf("%w: %w", apperrors.ErrComputerChoiceFailed, err)
	}

	result, err := uc.referee.Judge(input.PlayerChoice, computerChoice)
	if err != nil {
		return PlayGameOutput{}, fmt.Errorf("%w: %w", apperrors.ErrJudgeFailed, err)
	}

	return PlayGameOutput{
		PlayerChoice:   input.PlayerChoice,
		ComputerChoice: computerChoice,
		Result:         result,
	}, nil
}
