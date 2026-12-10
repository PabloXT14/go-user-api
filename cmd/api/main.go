package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/pabloxt14/go-user-api/internal/repositories"
	"github.com/pabloxt14/go-user-api/internal/routes"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to execute code", "error", err)
		return
	}

	slog.Info("all system offline")
}

func run() error {
	// REPOSITORY
	userRepository := repositories.NewUserRepository()

	server := http.Server{
		Addr:              ":8080",
		Handler:           routes.Setup(userRepository),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("🚀 Server is running on http://localhost%s", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
