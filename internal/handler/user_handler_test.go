package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diegobufalo/golang-template/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubUserService implementa UserService com funções plugáveis por teste.
type stubUserService struct {
	create  func(ctx context.Context, name, email string) (*domain.User, error)
	getByID func(ctx context.Context, id uuid.UUID) (*domain.User, error)
	list    func(ctx context.Context, page, size int) ([]domain.User, int64, error)
	update  func(ctx context.Context, id uuid.UUID, name, email *string) (*domain.User, error)
	delete  func(ctx context.Context, id uuid.UUID) error
}

func (s *stubUserService) Create(ctx context.Context, name, email string) (*domain.User, error) {
	return s.create(ctx, name, email)
}

func (s *stubUserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.getByID(ctx, id)
}

func (s *stubUserService) List(ctx context.Context, page, size int) ([]domain.User, int64, error) {
	return s.list(ctx, page, size)
}

func (s *stubUserService) Update(ctx context.Context, id uuid.UUID, name, email *string) (*domain.User, error) {
	return s.update(ctx, id, name, email)
}

func (s *stubUserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.delete(ctx, id)
}

func setupRouter(svc UserService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewUserHandler(svc)
	users := r.Group("/api/v1/users")
	users.POST("", h.Create)
	users.GET("", h.List)
	users.GET("/:id", h.GetByID)
	return r
}

func perform(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateReturns201(t *testing.T) {
	svc := &stubUserService{
		create: func(_ context.Context, name, email string) (*domain.User, error) {
			return &domain.User{ID: uuid.New(), Name: name, Email: email}, nil
		},
	}

	w := perform(setupRouter(svc), http.MethodPost, "/api/v1/users",
		`{"name":"Diego","email":"diego@example.com"}`)

	require.Equal(t, http.StatusCreated, w.Code)
	var res UserResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Equal(t, "Diego", res.Name)
	assert.NotEqual(t, uuid.Nil, res.ID)
}

func TestCreateReturns400WhenInvalid(t *testing.T) {
	w := perform(setupRouter(&stubUserService{}), http.MethodPost, "/api/v1/users",
		`{"name":"D","email":"email-invalido"}`)

	require.Equal(t, http.StatusBadRequest, w.Code)
	var res ErrorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Equal(t, "VALIDATION", res.Error)
}

func TestCreateReturns409WhenEmailTaken(t *testing.T) {
	svc := &stubUserService{
		create: func(_ context.Context, _, _ string) (*domain.User, error) {
			return nil, domain.ErrEmailTaken
		},
	}

	w := perform(setupRouter(svc), http.MethodPost, "/api/v1/users",
		`{"name":"Diego","email":"diego@example.com"}`)

	require.Equal(t, http.StatusConflict, w.Code)
	var res ErrorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Equal(t, "EMAIL_TAKEN", res.Error)
}

func TestGetByIDReturns404WhenMissing(t *testing.T) {
	svc := &stubUserService{
		getByID: func(_ context.Context, _ uuid.UUID) (*domain.User, error) {
			return nil, domain.ErrUserNotFound
		},
	}

	w := perform(setupRouter(svc), http.MethodGet, "/api/v1/users/"+uuid.NewString(), "")

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestListReturnsEnvelope(t *testing.T) {
	svc := &stubUserService{
		list: func(_ context.Context, page, size int) ([]domain.User, int64, error) {
			return []domain.User{{ID: uuid.New(), Name: "Diego", Email: "diego@example.com"}}, 1, nil
		},
	}

	w := perform(setupRouter(svc), http.MethodGet, "/api/v1/users?page=0&size=20", "")

	require.Equal(t, http.StatusOK, w.Code)
	var res PageResponse[UserResponse]
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Len(t, res.Data, 1)
	assert.Equal(t, int64(1), res.Total)
	assert.Equal(t, 20, res.Size)
}
