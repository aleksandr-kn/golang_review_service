package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"review-service/internal/broker"
	"review-service/internal/config"
	"review-service/internal/handler"
	"review-service/internal/repository"
	"review-service/internal/service"
	"review-service/internal/worker"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.Load()
	log.Printf("[main] конфигурация: port=%s, redis=%s, workers=%d, db=%s",
		cfg.Port, cfg.RedisAddr, cfg.WorkersCount, cfg.DBPath)

	repo, err := repository.NewSQLiteRepository(cfg.DBPath)
	if err != nil {
		log.Fatalf("[main] не удалось инициализировать БД: %v", err)
	}
	defer repo.Close()

	brk := broker.NewRedisBroker(cfg.RedisAddr)
	defer brk.Close()

	svc := service.NewReviewService(repo, brk)
	h := handler.NewHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/reviews", h.PostReview)
	r.Get("/reviews/{id}", h.GetReview)
	r.Get("/reviews", h.ListReviews)

	// Graceful shutdown по SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool := worker.NewPool(brk, svc, cfg.WorkersCount)
	pool.Start(ctx)
	log.Printf("[main] запущено %d воркеров", cfg.WorkersCount)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("[main] HTTP-сервер запущен на порту %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[main] ошибка HTTP-сервера: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("[main] получен сигнал завершения, останавливаем сервер...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[main] ошибка при остановке сервера: %v", err)
	}
	log.Println("[main] сервер остановлен")
}
