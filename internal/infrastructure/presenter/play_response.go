package presenter

import (
	"strings"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
)

type PlayResponse struct {
	PlayerChoice   string `json:"player_choice"`
	ComputerChoice string `json:"computer_choice"`
	Result         string `json:"result"`
	Message        string `json:"message"`
}

func ToPlayResponse(playerChoice, computerChoice domain.Choice, result domain.Result) PlayResponse {
	return PlayResponse{
		PlayerChoice:   string(playerChoice),
		ComputerChoice: string(computerChoice),
		Result:         string(result),
		Message:        messageFor(result, playerChoice, computerChoice),
	}
}

func messageFor(result domain.Result, player, computer domain.Choice) string {
	switch result {
	case domain.ResultEmpate:
		return "Empate! Joguem novamente."
	case domain.ResultVitoria:
		return victoryMessage(player, computer) + " Você ganhou!"
	case domain.ResultDerrota:
		return victoryMessage(computer, player) + " O computador ganhou!"
	default:
		return ""
	}
}

func victoryMessage(winner, loser domain.Choice) string {
	w := string(winner)
	l := string(loser)
	if len(w) > 0 {
		w = strings.ToUpper(w[:1]) + w[1:]
	}
	if len(l) > 0 {
		l = strings.ToUpper(l[:1]) + l[1:]
	}
	return w + " vence " + l + "."
}
