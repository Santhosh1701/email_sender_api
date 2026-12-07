package routes

import (
	"email_sender_api/internal/controller"
	"email_sender_api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	emailController *controller.EmailController,
	apiKey string,
) {

	api := router.Group("/api/v1")

	// Apply authentication middleware.
	api.Use(middleware.APIKeyAuth(apiKey))

	// Email endpoints.
	{
		api.POST(
			"/email/send",
			emailController.SendEmail,
		)
	}
}
