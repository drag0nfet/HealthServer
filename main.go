package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/drag0nfet/HealthServer/config"
)

type StepsData struct {
	Steps int    `json:"steps"`
	Date  string `json:"date"`
}

func stepsHandler(w http.ResponseWriter, r *http.Request) {
	var data StepsData
	json.NewDecoder(r.Body).Decode(&data)

	sendToTelegram(data.Steps)

	w.WriteHeader(http.StatusOK)
}

func sendToTelegram(steps int) error {
	return nil
}

func main() {
	appConfig, err := config.NewConfig()
	if err != nil {
		log.Fatalln(err)
	}

	listenErr := make(chan error)

	logger :=
		http.HandleFunc("/api/steps", stepsHandler)
	go func() {
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	runningApp := true
	var shutdownCh = make(chan os.Signal, 1)
	for runningApp {
		select {
		case err = <-listenErr:
			if err != nil {
				log.Print(errors.Join(err, fmt.Errorf("received listener error")))
				coreLogger.Error().Err(err).Msg("received listener error")
				shutdownCh <- os.Kill
			}
		// handle os system signal
		case sig := <-shutdownCh:
			coreLogger.Info().Msgf("shutdown signal received: %s", sig.String())
			// httpServerCancelFunc context.CancelFunc
			ctxTimeout, timeoutCancelFunc := context.WithTimeout(context.Background(), 10*time.Second)
			err = httpServer.Shutdown(ctxTimeout) // may returns ErrServerClosed
			defer timeoutCancelFunc()
			if err != nil {
				coreLogger.Error().Err(err).Msg("received http Shutdown error")
			}
			grpcServer.GracefulStop()
			coreLogger.Info().Msg("server loop stopped")
			runningApp = false
			break
		}
	}
}
