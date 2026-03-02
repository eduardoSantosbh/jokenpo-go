package random

import (
	"context"
	"crypto/rand"
	"math/big"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
	"github.com/eduardoSantosbh/jokenpo-go/internal/usecase"
)

var choices = []domain.Choice{domain.ChoicePedra, domain.ChoicePapel, domain.ChoiceTesoura}

type Provider struct{}

func NewProvider() *Provider {
	return &Provider{}
}

func (p *Provider) RandomChoice(_ context.Context) (domain.Choice, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(choices))))
	if err != nil {
		return domain.Choice(""), err
	}
	return choices[n.Int64()], nil
}

var _ usecase.RandomChoiceProvider = (*Provider)(nil)
