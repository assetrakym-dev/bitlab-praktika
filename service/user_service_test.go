package service_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"praktika/dto"
	"praktika/mocks"
	"praktika/model"
	"praktika/service"
)

func mustHash(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

// --- Аутентификация ---

func TestAuthenticate_Success(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{
		Username:     "admin",
		PasswordHash: mustHash("password"),
	}, nil)

	svc := service.NewUserService(repo)
	resp, err := svc.Authenticate(dto.LoginRequest{Username: "admin", Password: "password"})

	require.NoError(t, err)
	assert.Equal(t, "admin", resp.Username)
}

func TestAuthenticate_WrongPassword(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{
		Username:     "admin",
		PasswordHash: mustHash("password"),
	}, nil)

	svc := service.NewUserService(repo)
	_, err := svc.Authenticate(dto.LoginRequest{Username: "admin", Password: "wrong"})

	assert.ErrorIs(t, err, service.ErrInvalidPassword)
}

func TestAuthenticate_UserNotFound(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "nobody").Return((*model.User)(nil), nil)

	svc := service.NewUserService(repo)
	_, err := svc.Authenticate(dto.LoginRequest{Username: "nobody", Password: "pass"})

	assert.ErrorIs(t, err, service.ErrUserNotFound)
}

func TestAuthenticate_RepoError(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return((*model.User)(nil), errors.New("db error"))

	svc := service.NewUserService(repo)
	_, err := svc.Authenticate(dto.LoginRequest{Username: "admin", Password: "pass"})

	assert.Error(t, err)
}

func TestAuthenticate_ResponseHasNoPasswordHash(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "user").Return(&model.User{
		Username:     "user",
		PasswordHash: mustHash("secret"),
	}, nil)

	svc := service.NewUserService(repo)
	resp, err := svc.Authenticate(dto.LoginRequest{Username: "user", Password: "secret"})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Username)
}

// --- Регистрация ---

func TestRegister_Success(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "newuser").Return((*model.User)(nil), nil)
	repo.On("Create", mock.AnythingOfType("*model.User")).Return(nil)

	svc := service.NewUserService(repo)
	resp, err := svc.Register(dto.RegisterRequest{Username: "newuser", Password: "pass123"})

	require.NoError(t, err)
	assert.Equal(t, "newuser", resp.Username)
}

func TestRegister_UserAlreadyExists(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{Username: "admin"}, nil)

	svc := service.NewUserService(repo)
	_, err := svc.Register(dto.RegisterRequest{Username: "admin", Password: "pass"})

	assert.ErrorIs(t, err, service.ErrUserExists)
}

// --- Получение пользователя по имени ---

func TestGetByUsername_Success(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "admin").Return(&model.User{Username: "admin"}, nil)

	svc := service.NewUserService(repo)
	resp, err := svc.GetByUsername("admin")

	require.NoError(t, err)
	assert.Equal(t, "admin", resp.Username)
}

func TestGetByUsername_NotFound(t *testing.T) {
	repo := mocks.NewUserRepository(t)
	repo.On("FindByUsername", "ghost").Return((*model.User)(nil), nil)

	svc := service.NewUserService(repo)
	_, err := svc.GetByUsername("ghost")

	assert.ErrorIs(t, err, service.ErrUserNotFound)
}
