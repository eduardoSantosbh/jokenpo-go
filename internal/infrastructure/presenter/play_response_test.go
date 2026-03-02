package presenter

import (
	"strings"
	"testing"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
)

func TestToPlayResponse_GivenChoicesAndResult_WhenBuildResponse_ThenReturnsExpectedJSONFields(t *testing.T) {
	tests := []struct {
		name           string
		player         domain.Choice
		computer       domain.Choice
		result         domain.Result
		wantResult     string
		wantMsgContain string
	}{
		{
			name:           "Given victory result, When build response, Then returns vitoria and user win message",
			player:         domain.ChoicePedra,
			computer:       domain.ChoiceTesoura,
			result:         domain.ResultVitoria,
			wantResult:     "vitoria",
			wantMsgContain: "Você ganhou!",
		},
		{
			name:           "Given tie result, When build response, Then returns empate and tie message",
			player:         domain.ChoicePapel,
			computer:       domain.ChoicePapel,
			result:         domain.ResultEmpate,
			wantResult:     "empate",
			wantMsgContain: "Empate",
		},
		{
			name:           "Given defeat result, When build response, Then returns derrota and computer win message",
			player:         domain.ChoicePedra,
			computer:       domain.ChoicePapel,
			result:         domain.ResultDerrota,
			wantResult:     "derrota",
			wantMsgContain: "computador ganhou",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := ToPlayResponse(tt.player, tt.computer, tt.result)
			if resp.Result != tt.wantResult {
				t.Errorf("Result = %q, want %q", resp.Result, tt.wantResult)
			}
			if resp.PlayerChoice != string(tt.player) || resp.ComputerChoice != string(tt.computer) {
				t.Errorf("choices mismatch")
			}
			if resp.Message == "" || !strings.Contains(resp.Message, tt.wantMsgContain) {
				t.Errorf("Message = %q, should contain %q", resp.Message, tt.wantMsgContain)
			}
		})
	}
}
