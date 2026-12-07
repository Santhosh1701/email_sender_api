package dto

type EmailRequest struct {
	From      string `json:"to" binding:"required,email"`
	Subject string `json:"subject" binding:"required"`
	Name string `json:"name" binding:"required"`
	Body    string `json:"body" binding:"required"`
	IsHTML  bool   `json:"is_html"`
}
