package main

import (
	"1337B04RD/config"
	"1337B04RD/internal/adapters/inbound/httptransport"
	"1337B04RD/internal/adapters/inbound/httptransport/handler"
	"1337B04RD/internal/adapters/outbound/db"
	"1337B04RD/internal/adapters/outbound/db/postgres"
	"1337B04RD/internal/domain"
	"1337B04RD/pkg/logger"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.Load()
	if cfg.Help {
		fmt.Println("Usage: ...")
		return
	}

	logger.Init()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("Failed to connect to DB")
		os.Exit(1)
	}
	defer pool.Close()

	postRepo := postgres.NewPostgresPostRepo(pool)
	postService := domain.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postService)

	go func() {
		sigch := make(chan os.Signal, 1)
		signal.Notify(sigch, syscall.SIGINT, syscall.SIGTERM)
		<-sigch
		logger.Info("Shutting down server...")
		cancel()
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/posts", postHandler.GetPost)
	mux.HandleFunc("/posts/create", postHandler.CreatePost)

	srv := httptransport.NewServer(cfg.Port, mux)
	if err := srv.Start(ctx); err != nil {
		logger.Error(err.Error())
	}
}
