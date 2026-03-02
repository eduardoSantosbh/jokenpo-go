package apperrors

import "errors"

var (
	ErrInvalidChoice       = errors.New("escolha inválida: utilize pedra, papel ou tesoura")
	ErrComputerChoiceFailed = errors.New("failed to get computer choice")
	ErrJudgeFailed         = errors.New("failed to judge match")
)

const (
	LogEventPlayResult      = "play_result"
	LogEventPlayGameFailed  = "play_game_failed"
	LogEventServerStart     = "server_start"
	LogEventServerError     = "server_error"
	LogEventShutdown        = "server_shutdown"
	LogEventShutdownError   = "server_shutdown_error"
)

const (
	MsgPlayGameFailed   = "failed to execute play game"
	MsgServerListening  = "server listening"
	MsgServerError      = "server error"
	MsgShuttingDown     = "shutting down server"
	MsgShutdownError    = "shutdown error"
)

const (
	MsgAPIMethodNotAllowed = "Método não permitido."
	MsgAPIInvalidPayload   = "Payload JSON inválido."
	MsgAPIInternalError    = "Erro interno do servidor."
)
