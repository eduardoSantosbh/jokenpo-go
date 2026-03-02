package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
	"github.com/eduardoSantosbh/jokenpo-go/internal/usecase"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/apperrors"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/logger"
)

type mockPlayGameUseCase struct {
	output usecase.PlayGameOutput
	err    error
}

func (m *mockPlayGameUseCase) Execute(_ context.Context, _ usecase.PlayGameInput) (usecase.PlayGameOutput, error) {
	return m.output, m.err
}

type mockLogger struct{}

func (mockLogger) Info(string)                {}
func (mockLogger) Infow(string, ...interface{}) {}
func (mockLogger) Errorw(string, ...interface{}) {}
func (mockLogger) Sync() error               { return nil }

var _ logger.AppLogger = (*mockLogger)(nil)

func TestPlayHandler_GivenGETRequest_WhenServeHTTPPlay_ThenReturns405(t *testing.T) {
	uc := &mockPlayGameUseCase{}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	req := httptest.NewRequest(http.MethodGet, "/v1/play", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != apperrors.MsgAPIMethodNotAllowed {
		t.Errorf("error = %q, want %q", body.Error, apperrors.MsgAPIMethodNotAllowed)
	}
}

func TestPlayHandler_GivenInvalidJSONBody_WhenServeHTTPPlay_ThenReturns400(t *testing.T) {
	uc := &mockPlayGameUseCase{}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != apperrors.MsgAPIInvalidPayload {
		t.Errorf("error = %q, want %q", body.Error, apperrors.MsgAPIInvalidPayload)
	}
}

func TestPlayHandler_GivenInvalidChoiceInBody_WhenServeHTTPPlay_ThenReturns400(t *testing.T) {
	uc := &mockPlayGameUseCase{}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"lagarto"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != apperrors.ErrInvalidChoice.Error() {
		t.Errorf("error = %q, want %q", body.Error, apperrors.ErrInvalidChoice.Error())
	}
}

func TestPlayHandler_GivenUseCaseReturnsError_WhenServeHTTPPlay_ThenReturns500(t *testing.T) {
	ucErr := errors.New("falha no use case")
	uc := &mockPlayGameUseCase{err: ucErr}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"pedra"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != apperrors.MsgAPIInternalError {
		t.Errorf("error = %q, want %q", body.Error, apperrors.MsgAPIInternalError)
	}
}

func TestPlayHandler_GivenValidChoice_WhenServeHTTPPlay_ThenReturns200AndJSON(t *testing.T) {
	uc := &mockPlayGameUseCase{
		output: usecase.PlayGameOutput{
			PlayerChoice:   domain.ChoicePedra,
			ComputerChoice: domain.ChoiceTesoura,
			Result:         domain.ResultVitoria,
		},
	}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"pedra"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", rec.Header().Get("Content-Type"))
	}
	var body struct {
		PlayerChoice   string `json:"player_choice"`
		ComputerChoice string `json:"computer_choice"`
		Result         string `json:"result"`
		Message        string `json:"message"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.PlayerChoice != "pedra" || body.ComputerChoice != "tesoura" || body.Result != "vitoria" {
		t.Errorf("body = %+v", body)
	}
	if body.Message == "" {
		t.Error("empty message")
	}
}

func TestPlayHandler_GivenBodyLargerThanLimit_WhenServeHTTPPlay_ThenReturns400(t *testing.T) {
	uc := &mockPlayGameUseCase{}
	h := NewPlayHandler(uc, &mockLogger{}, 10)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"pedra"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != apperrors.MsgAPIInvalidPayload {
		t.Errorf("error = %q, want %q", body.Error, apperrors.MsgAPIInvalidPayload)
	}
}

func TestPlayHandler_GivenChoiceWithSpacesAndUpperCase_WhenServeHTTPPlay_ThenNormalizesAndReturns200(t *testing.T) {
	uc := &mockPlayGameUseCase{
		output: usecase.PlayGameOutput{
			PlayerChoice:   domain.ChoicePapel,
			ComputerChoice: domain.ChoicePedra,
			Result:         domain.ResultVitoria,
		},
	}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"  PAPEL  "}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body struct {
		PlayerChoice string `json:"player_choice"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.PlayerChoice != "papel" {
		t.Errorf("player_choice = %q (normalization), want papel", body.PlayerChoice)
	}
}

func TestRespondWithError_GivenMessageWithQuotesAndBackslash_WhenRespondError_ThenEscapesCorrectly(t *testing.T) {
	uc := &mockPlayGameUseCase{}
	h := NewPlayHandler(uc, &mockLogger{}, 1<<20)

	rec := httptest.NewRecorder()
	h.respondWithError(rec, http.StatusBadRequest, `message with "quotes" and \ backslash`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d", rec.Code)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body (escape): %v", err)
	}
	if body.Error != `message with "quotes" and \ backslash` {
		t.Errorf("error = %q", body.Error)
	}
}
