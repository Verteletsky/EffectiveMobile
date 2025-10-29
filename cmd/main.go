package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"subscriptions-service/internal/config"
	"subscriptions-service/internal/database"
	"subscriptions-service/internal/handler"
	"subscriptions-service/internal/logger"
	"subscriptions-service/internal/repository"
	"subscriptions-service/internal/router"

	"go.uber.org/zap"
)

// @title Subscriptions Service API
// @version 1.0
// @description REST API для управления подписками пользователей
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

func main() {
	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Инициализируем логгер
	log, err := logger.New(cfg.Logging.Level, cfg.Logging.Format)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting subscriptions service")

	// Подключаемся к БД
	db, err := database.New(&cfg.Database, log.Logger)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Инициализируем репозиторий
	subscriptionRepo := repository.NewSubscriptionRepository(db, log.Logger)

	// Инициализируем handlers
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionRepo, log.Logger)

	// Настраиваем роутер
	r := router.NewRouter(subscriptionHandler)

	// Создаем HTTP сервер с таймаутами для оптимизации
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.GetReadTimeout(),
		WriteTimeout: cfg.Server.GetWriteTimeout(),
		IdleTimeout:  cfg.Server.GetIdleTimeout(),
		// Увеличиваем лимиты для высокой нагрузки
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	// Запускаем сервер в горутине
	go func() {
		log.Info("Server starting",
			zap.String("host", cfg.Server.Host),
			zap.Int("port", cfg.Server.Port),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited")
}
