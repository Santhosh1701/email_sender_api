package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort      string
	SMTPHost     string
	SMTPPort     int
	SMTPEmail    string
	SMTPPassword string
	APIKey       string
	EmailFrom       string
	EmailTo       string
	FrontendURL string
}

func LoadConfig() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Println("Using system environment variables")
	}

	smtpPort, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))

	if err != nil {
		log.Fatal("Invalid SMTP port")
	}

	return &Config{
		AppPort: getEnv("PORT", getEnv("APP_PORT", "8080")),
		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     smtpPort,
		SMTPEmail:    getEnv("SMTP_EMAIL", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		APIKey:       getEnv("API_KEY", ""),
		EmailFrom:       getEnv("EMAIL_FROM", ""),
		EmailTo:       getEnv("EMAIL_TO", ""),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:8080"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
