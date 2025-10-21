package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	auditrepository "rrc-bot/internal/audit/repository"
	auditusecase "rrc-bot/internal/audit/usecase"
	"rrc-bot/internal/config"
	dh "rrc-bot/internal/delivery/http"
	tghandler "rrc-bot/internal/delivery/telegram"

	feedbackhandler "rrc-bot/internal/feedback/handler"
	feedbackrepo "rrc-bot/internal/feedback/repository"

	menurepo "rrc-bot/internal/menu/repository"
	menucase "rrc-bot/internal/menu/usecase"
	"rrc-bot/internal/scheduler"
	"rrc-bot/internal/security/usecase"
	"rrc-bot/internal/security/usecase/repository"
	"rrc-bot/internal/telegram"
	userrepo "rrc-bot/internal/user/repository"
	userusecase "rrc-bot/internal/user/usecase"

	"github.com/bradfitz/gomemcache/memcache"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"rrc-bot/internal/limiter"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.ValidateConfig(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	mc := memcache.New(cfg.Memcache.Addr)
	limiter := limiter.NewRateLimiter(mc, 10, time.Minute)

	log.Println("Memcache addr:", cfg.Memcache.Addr)

	db, err := menurepo.InitPg(ctx, cfg)
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()

	// init TG bot part
	bot, err := tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		log.Fatalf("failed to create Telegram bot: %s", err)
	}

	employeeRepo := userrepo.NewEmployeeRepositoryPostgres(db)
	regUseCase := userusecase.NewService(employeeRepo)

	menuRepo := menurepo.NewPostgresMenuBlockRepository(db)
	menuUsecase := menucase.NewMenuBlockUseCase(menuRepo)

	searchRepo := auditrepository.NewPostgresSearchRepository(db)
	searchServ := auditusecase.NewSearchService(searchRepo)

	feedbackRepo := feedbackrepo.NewFeedbackRepo(db)
	feedbackHandler := feedbackhandler.NewFeedbackHandler(feedbackRepo, bot, cfg.Telegram.AdminChatID)

	tgHandler := tghandler.NewTelegramHandler(regUseCase, searchServ, menuUsecase, bot, feedbackHandler, limiter)

	// feedback wiring
	tgHandler = tgHandler.WithAdminChatID(cfg.Telegram.AdminChatID).WithFeedbackRepo(feedbackRepo)

	tgBot := telegram.NewRRCBot(&cfg.Telegram, tgHandler, bot)
	tgBot.Start(ctx)

	log.Println("tgbot started")

	// Initialize dependencies
	mux := http.NewServeMux()

	repo := menurepo.NewPostgresMenuBlockRepository(db)
	useCase := menucase.NewMenuBlockUseCase(repo)
	handler := dh.NewMenuBlockHandler(useCase, searchServ, cfg.Auth)
	mux = dh.SetupRouter(mux, handler)

	// auth part
	authRepo := repository.NewAuthRepository(db)
	authSvc := usecase.NewAuthService(authRepo, cfg.Auth)
	authHandler := dh.NewAuthHandler(authSvc, cfg.Auth)
	mux = dh.SetupRouterAuth(mux, authHandler)

	router := dh.CorsMiddleware(cfg.Server.FrontendURL())(mux)

	// admin notifier
	adminNotifier := scheduler.NewNotifier(&cfg.Telegram, regUseCase, bot)
	go adminNotifier.StartNotifyRequestsAdmin(ctx)

	// Start HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	go func() {
		log.Printf("HTTP server started on %s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server ListenAndServe error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutdown signal received, stopping services...")

	cancel()

	ctx, shutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdown()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error shutting down server: %v", err)
	}

	log.Println("Service stopped gracefully.")
}
