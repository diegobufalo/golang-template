package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/diegobufalo/golang-template/internal/domain"
	"github.com/gin-gonic/gin"
)

// ErrorResponse é o formato único de erro do contrato front <-> API.
type ErrorResponse struct {
	Status    int       `json:"status"`
	Error     string    `json:"error"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{
		Status:    status,
		Error:     code,
		Message:   message,
		Timestamp: time.Now().UTC(),
	})
}

func validationError(c *gin.Context, err error) {
	writeError(c, http.StatusBadRequest, "VALIDATION", err.Error())
}

// domainError traduz erros sentinela do domain para status HTTP.
func domainError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(c, http.StatusNotFound, "NOT_FOUND", "usuário não encontrado")
	case errors.Is(err, domain.ErrEmailTaken):
		writeError(c, http.StatusConflict, "EMAIL_TAKEN", "e-mail já cadastrado")
	default:
		writeError(c, http.StatusInternalServerError, "INTERNAL", "erro interno")
	}
}
