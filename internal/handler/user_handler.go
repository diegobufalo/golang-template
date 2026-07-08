// Package handler é a camada HTTP: binding, validação e tradução de erros
// de domínio para status codes. Nenhuma regra de negócio vive aqui.
package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/diegobufalo/golang-template/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// UserService é o contrato consumido pelo handler (interface no consumidor).
type UserService interface {
	Create(ctx context.Context, name, email string) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	List(ctx context.Context, page, size int) ([]domain.User, int64, error)
	Update(ctx context.Context, id uuid.UUID, name, email *string) (*domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type CreateUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=120"`
	Email string `json:"email" binding:"required,email,max=180"`
}

// UpdateUserRequest usa ponteiros para diferenciar "não enviado" de "vazio".
type UpdateUserRequest struct {
	Name  *string `json:"name" binding:"omitempty,min=2,max=120"`
	Email *string `json:"email" binding:"omitempty,email,max=180"`
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// PageResponse é o envelope de paginação padrão do contrato front <-> API.
type PageResponse[T any] struct {
	Data  []T   `json:"data"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
	Total int64 `json:"total"`
}

func toResponse(u *domain.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// Create godoc
// @Summary  Cria um usuário
// @Tags     users
// @Accept   json
// @Produce  json
// @Param    request body CreateUserRequest true "Dados do usuário"
// @Success  201 {object} UserResponse
// @Failure  400 {object} ErrorResponse
// @Failure  409 {object} ErrorResponse
// @Router   /users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError(c, err)
		return
	}

	user, err := h.svc.Create(c.Request.Context(), req.Name, req.Email)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toResponse(user))
}

// List godoc
// @Summary  Lista usuários paginados
// @Tags     users
// @Produce  json
// @Param    page query int false "Página (começa em 0)" default(0)
// @Param    size query int false "Tamanho da página"    default(20)
// @Success  200 {object} PageResponse[UserResponse]
// @Router   /users [get]
func (h *UserHandler) List(c *gin.Context) {
	var query struct {
		Page int `form:"page,default=0" binding:"gte=0"`
		Size int `form:"size,default=20" binding:"gte=1,lte=100"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		validationError(c, err)
		return
	}

	users, total, err := h.svc.List(c.Request.Context(), query.Page, query.Size)
	if err != nil {
		domainError(c, err)
		return
	}

	data := make([]UserResponse, 0, len(users))
	for i := range users {
		data = append(data, toResponse(&users[i]))
	}
	c.JSON(http.StatusOK, PageResponse[UserResponse]{
		Data:  data,
		Page:  query.Page,
		Size:  query.Size,
		Total: total,
	})
}

// GetByID godoc
// @Summary  Busca um usuário por id
// @Tags     users
// @Produce  json
// @Param    id path string true "ID do usuário (UUID)"
// @Success  200 {object} UserResponse
// @Failure  404 {object} ErrorResponse
// @Router   /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	user, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusOK, toResponse(user))
}

// Update godoc
// @Summary  Atualiza um usuário (parcial: campos omitidos são mantidos)
// @Tags     users
// @Accept   json
// @Produce  json
// @Param    id      path string            true "ID do usuário (UUID)"
// @Param    request body UpdateUserRequest true "Campos a atualizar"
// @Success  200 {object} UserResponse
// @Failure  404 {object} ErrorResponse
// @Failure  409 {object} ErrorResponse
// @Router   /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError(c, err)
		return
	}

	user, err := h.svc.Update(c.Request.Context(), id, req.Name, req.Email)
	if err != nil {
		domainError(c, err)
		return
	}
	c.JSON(http.StatusOK, toResponse(user))
}

// Delete godoc
// @Summary  Remove um usuário
// @Tags     users
// @Param    id path string true "ID do usuário (UUID)"
// @Success  204
// @Failure  404 {object} ErrorResponse
// @Router   /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		domainError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func pathID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION", "id deve ser um UUID válido")
		return uuid.Nil, false
	}
	return id, true
}
