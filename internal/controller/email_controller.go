
package controller

import (
    "log"
    "net/http"

    "email_sender_api/internal/dto"
    "email_sender_api/internal/service"
    "email_sender_api/internal/utils"

    "github.com/gin-gonic/gin"
)

type EmailController struct {
    emailService *service.EmailService
}

func NewEmailController(
    emailService *service.EmailService,
) *EmailController {
    return &EmailController{
        emailService: emailService,
    }
}

func (ec *EmailController) SendEmail(c *gin.Context) {

    var request dto.EmailRequest

    if err := c.ShouldBindJSON(&request); err != nil {
        utils.BadRequest(
            c,
            "Invalid email request: "+err.Error(),
        )
        return
    }

    err := ec.emailService.Send(
        request.From,
        request.Subject,
        request.Name,
        request.Body,
        request.IsHTML,
    )

    if err != nil {
        log.Printf("Email sending failed: %v", err)

        utils.InternalServerError(
            c,
            "Unable to send email",
        )
        return
    }

    utils.SuccessResponse(
        c,
        http.StatusOK,
        "Email sent successfully",
    )
}
