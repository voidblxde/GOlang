package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	PGPPublicKey    string
	PGPPrivateKey   string
	HMACSecret      string
	SMTPHost        string
	SMTPPort        int
	SMTPUser        string
	SMTPPass        string
	LogLevel        string
	SchedulerPeriod time.Duration
	BankRateMargin  float64
	CORSOrigin      string
}

func Load() *Config {
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	schedulerHours, _ := strconv.Atoi(getEnv("SCHEDULER_HOURS", "12"))
	margin, _ := strconv.ParseFloat(getEnv("BANK_RATE_MARGIN", "5"), 64)

	return &Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://bank:bank@localhost:5432/bank?sslmode=disable"),
		JWTSecret:       getEnv("JWT_SECRET", "change-me-in-production"),
		PGPPublicKey:    os.Getenv("PGP_PUBLIC_KEY"),
		PGPPrivateKey:   os.Getenv("PGP_PRIVATE_KEY"),
		HMACSecret:      getEnv("HMAC_SECRET", "hmac-secret-key"),
		SMTPHost:        getEnv("SMTP_HOST", "smtp.example.com"),
		SMTPPort:        smtpPort,
		SMTPUser:        getEnv("SMTP_USER", "noreply@example.com"),
		SMTPPass:        getEnv("SMTP_PASS", ""),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		SchedulerPeriod: time.Duration(schedulerHours) * time.Hour,
		BankRateMargin:  margin,
		CORSOrigin:      getEnv("CORS_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
