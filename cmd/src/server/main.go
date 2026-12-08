package main

import (
	"log"

	"email_sender_api/internal/config"
	"email_sender_api/internal/controller"
	"email_sender_api/internal/middleware"
	"email_sender_api/internal/routes"
	"email_sender_api/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {

	// 1. Load configuration.
	cfg := config.LoadConfig()

	if cfg.SMTPEmail == "" || cfg.SMTPPassword == "" {
		log.Fatal("SMTP credentials are missing")
	}

	if cfg.APIKey == "" {
		log.Fatal("API key is missing")
	}

	// 2. Initialize SMTP service.
	// smtpService := service.NewSMTPService(
	// 	cfg.SMTPHost,
	// 	cfg.SMTPPort,
	// 	cfg.SMTPEmail,
	// 	cfg.SMTPPassword,
	// )

	smtpService := service.NewSMTPService(
		cfg.SMTPHost,
		cfg.SMTPPort,
		cfg.SMTPEmail,
		cfg.SMTPPassword,
		cfg.EmailFrom,
		cfg.EmailTo,
	)

	// 3. Initialize email service.
	emailService := service.NewEmailService(
		smtpService,
	)

	// 4. Initialize controller.
	emailController := controller.NewEmailController(
		emailService,
	)

	// 5. Create Gin router.
	router := gin.Default()

	router.Use(middleware.CORSMiddleware())

	// 6. Register API routes.
	routes.SetupRoutes(
		router,
		emailController,
		cfg.APIKey,
	)

	// 7. Start HTTP server.
	log.Println("Email service running on port:", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal("Server startup failed:", err)
	}
}
