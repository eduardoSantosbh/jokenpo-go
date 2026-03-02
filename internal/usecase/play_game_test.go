package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
)

type stubRandomChoice struct {
	choice domain.Choice
	err    error
}

func (s *stubRandomChoice) RandomChoice(_ context.Context) (domain.Choice, error) {
	if s.err != nil {
		return domain.Choice(""), s.err
	}
	return s.choice, nil
}

func TestPlayGame_Execute_GivenPlayerAndStubChoice_WhenExecute_ThenReturnsExpectedResult(t *testing.T) {
	tests := []struct {
		name           string
		playerChoice   domain.Choice
		computerStub   domain.Choice
		wantResult     domain.Result
		wantComputer   domain.Choice
	}{
		{
			name:         "Given player rock and computer scissors, When execute, Then player wins",
			playerChoice: domain.ChoicePedra,
			computerStub: domain.ChoiceTesoura,
			wantResult:   domain.ResultVitoria,
			wantComputer: domain.ChoiceTesoura,
		},
		{
			name:         "Given player and computer rock, When execute, Then tie",
			playerChoice: domain.ChoicePedra,
			computerStub: domain.ChoicePedra,
			wantResult:   domain.ResultEmpate,
			wantComputer: domain.ChoicePedra,
		},
		{
			name:         "Given player rock and computer paper, When execute, Then player loses",
			playerChoice: domain.ChoicePedra,
			computerStub: domain.ChoicePapel,
			wantResult:   domain.ResultDerrota,
			wantComputer: domain.ChoicePapel,
		},
	}

	referee := domain.NewReferee()
	errStub := errors.New("random provider failure")
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			uc := NewPlayGame(referee, &stubRandomChoice{choice: testCase.computerStub})
			out, err := uc.Execute(context.Background(), PlayGameInput{PlayerChoice: testCase.playerChoice})
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if out.Result != testCase.wantResult {
				t.Errorf("Result = %q, want %q", out.Result, testCase.wantResult)
			}
			if out.ComputerChoice != testCase.wantComputer {
				t.Errorf("ComputerChoice = %q, want %q", out.ComputerChoice, testCase.wantComputer)
			}
			if out.PlayerChoice != testCase.playerChoice {
				t.Errorf("PlayerChoice = %q, want %q", out.PlayerChoice, testCase.playerChoice)
			}
		})
	}

	t.Run("Given random provider that fails, When execute, Then returns error", func(t *testing.T) {
		uc := NewPlayGame(referee, &stubRandomChoice{err: errStub})
		_, err := uc.Execute(context.Background(), PlayGameInput{PlayerChoice: domain.ChoicePedra})
		if err == nil {
			t.Fatal("Execute() expected error when RandomChoice fails")
		}
		if !errors.Is(err, errStub) {
			t.Errorf("Execute() error = %v, expected to contain %v", err, errStub)
		}
	})
}
