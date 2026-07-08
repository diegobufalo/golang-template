package service

import (
	"context"
	"testing"

	"github.com/diegobufalo/golang-template/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct{ mock.Mock }

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if u := args.Get(0); u != nil {
		return u.(*domain.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockUserRepo) FindAll(ctx context.Context, limit, offset int) ([]domain.User, int64, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]domain.User), args.Get(1).(int64), args.Error(2)
}

func (m *mockUserRepo) Update(ctx context.Context, user *domain.User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func TestCreateNormalizesFields(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("Create", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.Name == "Diego" && u.Email == "diego@example.com"
	})).Return(nil)

	svc := NewUserService(repo)
	user, err := svc.Create(context.Background(), "  Diego  ", " DIEGO@Example.COM ")

	require.NoError(t, err)
	assert.Equal(t, "Diego", user.Name)
	assert.Equal(t, "diego@example.com", user.Email)
	repo.AssertExpectations(t)
}

func TestCreatePropagatesEmailTaken(t *testing.T) {
	repo := new(mockUserRepo)
	repo.On("Create", mock.Anything, mock.Anything).Return(domain.ErrEmailTaken)

	svc := NewUserService(repo)
	_, err := svc.Create(context.Background(), "Diego", "diego@example.com")

	assert.ErrorIs(t, err, domain.ErrEmailTaken)
}

func TestUpdateKeepsOmittedFields(t *testing.T) {
	id := uuid.New()
	repo := new(mockUserRepo)
	repo.On("FindByID", mock.Anything, id).
		Return(&domain.User{ID: id, Name: "Diego", Email: "diego@example.com"}, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.Name == "Diego Bufalo" && u.Email == "diego@example.com"
	})).Return(nil)

	svc := NewUserService(repo)
	newName := "Diego Bufalo"
	user, err := svc.Update(context.Background(), id, &newName, nil)

	require.NoError(t, err)
	assert.Equal(t, "Diego Bufalo", user.Name)
	assert.Equal(t, "diego@example.com", user.Email)
	repo.AssertExpectations(t)
}

func TestListClampsPagination(t *testing.T) {
	repo := new(mockUserRepo)
	// page e size inválidos caem no padrão: size 20, offset 0
	repo.On("FindAll", mock.Anything, 20, 0).Return([]domain.User{}, int64(0), nil)

	svc := NewUserService(repo)
	_, _, err := svc.List(context.Background(), -1, 999)

	require.NoError(t, err)
	repo.AssertExpectations(t)
}
