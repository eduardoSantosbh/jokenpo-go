package usecase

import (
	"context"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
)

type PlayGameUseCase interface {
	Execute(ctx context.Context, input PlayGameInput) (PlayGameOutput, error)
}

type PlayGameInput struct {
	PlayerChoice domain.Choice
}

type PlayGameOutput struct {
	PlayerChoice   domain.Choice
	ComputerChoice domain.Choice
	Result         domain.Result
}
