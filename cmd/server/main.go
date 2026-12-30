package main

import (
	"context"
	"finalProject/internal/app"
	"finalProject/internal/config"
	"finalProject/internal/database"
	"finalProject/internal/logger"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	log := logger.New()

	db := database.Connect(cfg.DB)
	defer db.Close()

	server := app.Setup(db, log, cfg)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Info("server started", "port", cfg.Port)
		if err := server.Listen(":" + cfg.Port); err != nil {
			log.Error("server error", "error", err)
		}
	}()

	<-quit
	log.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.ShutdownWithContext(ctx); err != nil {
		log.Error("graceful shutdown error", "error", err)
		return
	}
	log.Info("server stopped")
}
