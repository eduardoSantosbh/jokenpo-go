package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
	"github.com/eduardoSantosbh/jokenpo-go/internal/infrastructure/presenter"
	"github.com/eduardoSantosbh/jokenpo-go/internal/usecase"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/apperrors"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/logger"
)

type PlayRequest struct {
	Choice string `json:"choice"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type PlayHandler struct {
	playGame           usecase.PlayGameUseCase
	log                logger.AppLogger
	maxRequestBodyBytes int64
}

func NewPlayHandler(playGame usecase.PlayGameUseCase, log logger.AppLogger, maxRequestBodyBytes int64) *PlayHandler {
	if maxRequestBodyBytes <= 0 {
		maxRequestBodyBytes = 1 << 20
	}
	return &PlayHandler{
		playGame:            playGame,
		log:                 log,
		maxRequestBodyBytes: maxRequestBodyBytes,
	}
}

func (h *PlayHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.respondWithError(w, http.StatusMethodNotAllowed, apperrors.MsgAPIMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestBodyBytes)

	var req PlayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, apperrors.MsgAPIInvalidPayload)
		return
	}

	choice := domain.Choice(strings.ToLower(strings.TrimSpace(req.Choice)))
	if !choice.IsValid() {
		h.respondWithError(w, http.StatusBadRequest, apperrors.ErrInvalidChoice.Error())
		return
	}

	out, err := h.playGame.Execute(r.Context(), usecase.PlayGameInput{PlayerChoice: choice})
	if err != nil {
		h.log.Errorw(apperrors.LogEventPlayGameFailed, "msg", apperrors.MsgPlayGameFailed, "error", err)
		h.respondWithError(w, http.StatusInternalServerError, apperrors.MsgAPIInternalError)
		return
	}

	h.log.Infow(apperrors.LogEventPlayResult,
		"player_choice", out.PlayerChoice,
		"computer_choice", out.ComputerChoice,
		"result", out.Result,
	)


	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(presenter.ToPlayResponse(out.PlayerChoice, out.ComputerChoice, out.Result))
}

func (h *PlayHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
