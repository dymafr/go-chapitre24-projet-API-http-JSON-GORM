package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

func main() {
	ctx, close := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer close()

	todoStore, err := NewTodoStore()
	if err != nil {
		logger.Error("Erreur connexion db", "err", err)
		return
	}
	defer todoStore.Close()
	todoHandlers := NewTodoHandlers(todoStore)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      CreateRouter(todoHandlers),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	go func() {
		logger.Info("Lancement du serveur", "Addr", ":8080", "env", "dev")
		if err := server.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) {
			logger.Error("Erreur lancement du serveur", "err", err)
		}
	}()

	<-ctx.Done()
	shutCtx, force := context.WithTimeout(context.Background(), 5*time.Second)
	defer force()
	if err := server.Shutdown(shutCtx); err != nil {
		logger.Error("Serveur coupé brutalement", "err", err)
	} else {
		logger.Info("Serveur coupé proprement")
	}

}
