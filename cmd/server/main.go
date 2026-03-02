package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eduardoSantosbh/jokenpo-go/internal/domain"
	apihttp "github.com/eduardoSantosbh/jokenpo-go/internal/infrastructure/api/http"
	"github.com/eduardoSantosbh/jokenpo-go/internal/infrastructure/random"
	"github.com/eduardoSantosbh/jokenpo-go/internal/usecase"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/apperrors"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/config"
	"github.com/eduardoSantosbh/jokenpo-go/pkg/logger"
)

func main() {
	cfg := config.Load()

	var log *logger.Logger
	var err error
	if os.Getenv("GO_ENV") == "production" {
		log, err = logger.NewProduction()
	} else {
		log, err = logger.New()
	}
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	referee := domain.NewReferee()
	randomProvider := random.NewProvider()
	playGame := usecase.NewPlayGame(referee, randomProvider)
	playHandler := apihttp.NewPlayHandler(playGame, log, cfg.MaxRequestBodyBytes)
	router := apihttp.Routes(playHandler)

	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		log.Infow(apperrors.LogEventServerStart, "msg", apperrors.MsgServerListening, "addr", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorw(apperrors.LogEventServerError, "msg", apperrors.MsgServerError, "error", fmt.Errorf("listen %s: %w", addr, err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Infow(apperrors.LogEventShutdown, "msg", apperrors.MsgShuttingDown)
	if err := server.Shutdown(context.Background()); err != nil {
		log.Errorw(apperrors.LogEventShutdownError, "msg", apperrors.MsgShutdownError, "error", err)
	}
}
