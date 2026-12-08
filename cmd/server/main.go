package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Lc9real/Taketori/internal/auth"
	"github.com/Lc9real/Taketori/internal/config"
	"github.com/Lc9real/Taketori/internal/database"
	"github.com/Lc9real/Taketori/internal/session"
	"github.com/Lc9real/Taketori/internal/user"
)

func main() {
	cfg := config.Load()
	runServer(cfg)
}

func runServer(cfg *config.Config) {

	slog.Info("Starting server")
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		slog.Error("Couldnt launch database connection", "err", err)
		return
	}

	mux := http.NewServeMux()
	userRepository := user.NewRepository(db.DB)
	sessionRepository := session.NewRepository(db.DB)

	authService := auth.NewService(userRepository)
	authHandler := auth.NewHandler(authService)
	authMiddleware := auth.Middleware(userRepository)

	sessionService := session.NewService(sessionRepository)
	sessionHandler := session.NewHandler(sessionService)

	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)
	mux.HandleFunc("POST /api/login", authHandler.Login)

	mux.Handle(
		"POST /api/logout",
		authMiddleware(http.HandlerFunc(authHandler.Logout)),
	)

	mux.Handle(
		"POST /api/sessions/start",
		authMiddleware(http.HandlerFunc(sessionHandler.StartSession)),
	)

	mux.Handle(
		"POST /api/sessions/trial",
		authMiddleware(http.HandlerFunc(sessionHandler.FinishTrialCreateNext)),
	)
	mux.Handle(
		"POST /api/sessions/finish",
		authMiddleware(http.HandlerFunc(sessionHandler.FinishSession)),
	)
	mux.Handle(
		"GET /api/users/{userId}/sessions",
		authMiddleware(http.HandlerFunc(sessionHandler.GetSessions)),
	)
	mux.Handle(
		"GET /api/sessions/{sessionId}",
		authMiddleware(http.HandlerFunc(sessionHandler.GetSession)),
	)
	mux.Handle(
		"POST /api/users/create",
		authMiddleware(http.HandlerFunc(userHandler.CreateUser)),
	)
	mux.Handle(
		"POST /api/users/assign",
		authMiddleware(http.HandlerFunc(userHandler.AssignRoleToUser)),
	)

	mux.Handle(
		"GET /api/users",
		authMiddleware(http.HandlerFunc(userHandler.GetUsers)),
	)

	mux.Handle(
		"POST /api/users/changePassword",
		authMiddleware(http.HandlerFunc(userHandler.ChangePassword)),
	)

	mux.Handle(
		"DELETE /api/users/role",
		authMiddleware(http.HandlerFunc(userHandler.RemoveRole)),
	)

	mux.Handle(
		"POST /api/users/current",
		authMiddleware(http.HandlerFunc(userHandler.GetCurrentUser)),
	)

	registerFrontend(mux)

	httpServer := &http.Server{
		Addr:              cfg.Server.Host + ":" + cfg.Server.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("Starting HTTP server...")

		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server error", "err", err)
			os.Exit(1)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()

		sigChan := make(chan os.Signal, 5)
		signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

		<-sigChan
		slog.Info("Shutting down server")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		err := httpServer.Shutdown(shutdownCtx)
		if err != nil {
			slog.Error("Timeout shutting down http server", "err", err)
		} else {
			slog.Info("Successfully shutdown HTTP server")
		}

		err = db.Disconnect()
		if err != nil {
			slog.Error("Error while disconnecting database", "err", err)
		}
	}()

	wg.Wait()

	slog.Info("Succesfully shutdown server")

}
