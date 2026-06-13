package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stepabank/internal/config"
	"stepabank/internal/crypto"
	"stepabank/internal/handler"
	"stepabank/internal/repository"
	"stepabank/internal/router"
	"stepabank/internal/service"
)

func main() {
	cfg := config.Load()
	logger := service.NewLogger(cfg.LogLevel)
	log := logger.Logger

	pubKey, privKey := cfg.PGPPublicKey, cfg.PGPPrivateKey
	if pubKey == "" || privKey == "" {
		log.Warn("PGP keys not set, using temporary dev keys")
		pub, priv, err := crypto.GeneratePGPKeyPair("StepaBank", "dev", "dev@stepabank.local")
		if err != nil {
			log.Fatalf("generate pgp keys: %v", err)
		}
		pubKey, privKey = pub, priv
	}

	encryptor, err := crypto.NewPGPEncryptor(pubKey, privKey)
	if err != nil {
		log.Fatalf("init pgp encryptor: %v", err)
	}

	db, err := repository.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	for _, migration := range []string{
		"migrations/001_init.sql",
		"migrations/002_cards_pgp_text.sql",
	} {
		if err := db.RunMigrations(migration); err != nil {
			log.Warnf("migration %s: %v (may already be applied)", migration, err)
		}
	}
	log.Info("connected to database")

	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	cardRepo := repository.NewCardRepository(db)
	creditRepo := repository.NewCreditRepository(db)

	cbr := service.NewCBRService(cfg, log)
	email := service.NewEmailService(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, logger)

	authSvc := service.NewAuthService(userRepo, cfg)
	accountSvc := service.NewAccountService(accountRepo)
	transferSvc := service.NewTransferService(accountRepo)
	cardSvc := service.NewCardService(cardRepo, accountRepo, userRepo, encryptor, cfg.HMACSecret, email)
	creditSvc := service.NewCreditService(creditRepo, accountRepo, userRepo, cbr, email, log)
	analyticsSvc := service.NewAnalyticsService(accountRepo, creditRepo, cbr)

	scheduler := service.NewScheduler(creditSvc, cfg.SchedulerPeriod, log)
	scheduler.Start()
	defer scheduler.Stop()

	authH := handler.NewAuthHandler(authSvc)
	accountH := handler.NewAccountHandler(accountSvc)
	cardH := handler.NewCardHandler(cardSvc)
	transferH := handler.NewTransferHandler(transferSvc)
	creditH := handler.NewCreditHandler(creditSvc)
	analyticsH := handler.NewAnalyticsHandler(analyticsSvc)

	r := router.New(authSvc, authH, accountH, cardH, transferH, creditH, analyticsH, log)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Infof("server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Errorf("server shutdown error: %v", err)
	}
	fmt.Println("server stopped")
}
