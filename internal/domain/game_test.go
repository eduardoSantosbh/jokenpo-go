package domain

import (
	"errors"
	"testing"

	"github.com/eduardoSantosbh/jokenpo-go/pkg/apperrors"
)

func TestReferee_Judge_BusinessRules_GivenPlayerAndOpponent_WhenJudge_ThenReturnsExpectedResult(t *testing.T) {
	ref := NewReferee()
	tests := []struct {
		name     string
		player   Choice
		opponent Choice
		want     Result
		wantErr  error
	}{
		{
			name:     "Given same choice (rock), When judge, Then returns tie",
			player:   ChoicePedra,
			opponent: ChoicePedra,
			want:     ResultEmpate,
			wantErr:  nil,
		},
		{
			name:     "Given player paper and opponent rock, When judge, Then player wins",
			player:   ChoicePapel,
			opponent: ChoicePedra,
			want:     ResultVitoria,
			wantErr:  nil,
		},
		{
			name:     "Given player scissors and opponent rock, When judge, Then player loses",
			player:   ChoiceTesoura,
			opponent: ChoicePedra,
			want:     ResultDerrota,
			wantErr:  nil,
		},
		{
			name:     "Given invalid opponent choice, When judge, Then returns invalid choice error",
			player:   ChoicePedra,
			opponent: Choice("invalid"),
			want:     "",
			wantErr:  apperrors.ErrInvalidChoice,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := ref.Judge(testCase.player, testCase.opponent)

			if testCase.wantErr != nil {
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("Judge() error = %v, wantErr %v", err, testCase.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Judge() unexpected error = %v", err)
			}

			if got != testCase.want {
				t.Errorf("Judge() got = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestChoice_IsValid_GivenChoice_WhenValidated_ThenReturnsExpectedBool(t *testing.T) {
	tests := []struct {
		name   string
		choice Choice
		want   bool
	}{
		{
			name:   "Given predefined valid choice (rock), When validated, Then returns true",
			choice: ChoicePedra,
			want:   true,
		},
		{
			name:   "Given out-of-domain string (lizard), When validated, Then returns false",
			choice: Choice("Lizard"),
			want:   false,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.choice.IsValid(); got != testCase.want {
				t.Errorf("IsValid() = %v, want %v", got, testCase.want)
			}
		})
	}
}
