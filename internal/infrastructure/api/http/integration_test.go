package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
	"github.com/eduardoSantosbh/jokenpo-go/internal/infrastructure/random"
	"github.com/eduardoSantosbh/jokenpo-go/internal/usecase"
)

type stubRandomChoice struct {
	choice domain.Choice
}

func (s *stubRandomChoice) RandomChoice(_ context.Context) (domain.Choice, error) {
	return s.choice, nil
}

func buildTestRouter(t *testing.T) http.Handler {
	t.Helper()
	referee := domain.NewReferee()
	rnd := &stubRandomChoice{choice: domain.ChoiceTesoura}
	playGame := usecase.NewPlayGame(referee, rnd)
	log := &mockLogger{}
	playHandler := NewPlayHandler(playGame, log, 1<<20)
	return Routes(playHandler)
}

func TestIntegration_GivenPOSTv1playWithValidChoice_WhenCalled_ThenReturns200AndVictoryResult(t *testing.T) {
	router := buildTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"pedra"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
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
	if body.PlayerChoice != "pedra" {
		t.Errorf("player_choice = %q, want pedra", body.PlayerChoice)
	}
	if body.ComputerChoice != "tesoura" {
		t.Errorf("computer_choice = %q (stub), want tesoura", body.ComputerChoice)
	}
	if body.Result != "vitoria" {
		t.Errorf("result = %q, want vitoria (pedra vence tesoura)", body.Result)
	}
	if body.Message == "" {
		t.Error("empty message")
	}
}

func TestIntegration_GivenPOSTv1playWithSameChoice_WhenCalled_ThenReturns200AndTie(t *testing.T) {
	referee := domain.NewReferee()
	rnd := &stubRandomChoice{choice: domain.ChoicePedra}
	playGame := usecase.NewPlayGame(referee, rnd)
	router := Routes(NewPlayHandler(playGame, &mockLogger{}, 1<<20))

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"pedra"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Result != "empate" {
		t.Errorf("result = %q, want empate", body.Result)
	}
}

func TestIntegration_GivenPOSTv1playWithInvalidChoice_WhenCalled_ThenReturns400(t *testing.T) {
	router := buildTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"invalido"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error == "" {
		t.Error("expected error in body")
	}
}

func TestIntegration_GivenGETv1health_WhenCalled_ThenReturns200AndStatusUp(t *testing.T) {
	router := buildTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /v1/health status = %d, want 200", rec.Code)
	}
	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Status != "up" {
		t.Errorf("status = %q, want up", body.Status)
	}
}

func TestIntegration_GivenGETv1ready_WhenCalled_ThenReturns200AndStatusUp(t *testing.T) {
	router := buildTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/v1/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /v1/ready status = %d, want 200", rec.Code)
	}
	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Status != "up" {
		t.Errorf("status = %q, want up", body.Status)
	}
}

func TestIntegration_GivenRealRandomProvider_WhenPOSTv1play_ThenReturns200AndValidResult(t *testing.T) {
	referee := domain.NewReferee()
	randomProvider := random.NewProvider()
	playGame := usecase.NewPlayGame(referee, randomProvider)
	router := Routes(NewPlayHandler(playGame, &mockLogger{}, 1<<20))

	req := httptest.NewRequest(http.MethodPost, "/v1/play", strings.NewReader(`{"choice":"papel"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body struct {
		PlayerChoice   string `json:"player_choice"`
		ComputerChoice string `json:"computer_choice"`
		Result         string `json:"result"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	validResults := map[string]bool{"empate": true, "vitoria": true, "derrota": true}
	if !validResults[body.Result] {
		t.Errorf("result = %q, must be empate, vitoria or derrota", body.Result)
	}
	validChoices := map[string]bool{"pedra": true, "papel": true, "tesoura": true}
	if !validChoices[body.ComputerChoice] {
		t.Errorf("computer_choice = %q invalid", body.ComputerChoice)
	}
	if body.PlayerChoice != "papel" {
		t.Errorf("player_choice = %q, want papel", body.PlayerChoice)
	}
}
