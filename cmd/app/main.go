package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/a1lexanderr/pr-service/internal/config"
	"github.com/a1lexanderr/pr-service/internal/handler"
	"github.com/a1lexanderr/pr-service/internal/repository/postgres"
	"github.com/a1lexanderr/pr-service/internal/usecase"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := postgres.NewDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbPool.Close()

	if err := applyMigrations(context.Background(), dbPool); err != nil {
		log.Fatalf("Failed to apply migrations: %v", err)
	}

	userRepo := postgres.NewUserRepo(dbPool)
	teamRepo := postgres.NewTeamRepo(dbPool)
	prRepo := postgres.NewPRRepo(dbPool)

	service := usecase.NewService(userRepo, teamRepo, prRepo)

	h := handler.NewHandler(service)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: h.InitRoutes(),
	}

	go func() {
		log.Printf("Server starting on port %s...", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
