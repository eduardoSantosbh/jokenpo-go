package domain

type Choice string

const (
	ChoicePedra   Choice = "pedra"
	ChoicePapel   Choice = "papel"
	ChoiceTesoura Choice = "tesoura"
)

type Result string

const (
	ResultEmpate  Result = "empate"
	ResultVitoria Result = "vitoria"
	ResultDerrota Result = "derrota"
)

var validChoices = map[Choice]struct{}{
	ChoicePedra:   {},
	ChoicePapel:   {},
	ChoiceTesoura: {},
}

func (c Choice) IsValid() bool {
	_, ok := validChoices[c]
	return ok
}
