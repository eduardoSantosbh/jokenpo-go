package usecase

import (
	"context"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
)

type RandomChoiceProvider interface {
	RandomChoice(ctx context.Context) (domain.Choice, error)
}
