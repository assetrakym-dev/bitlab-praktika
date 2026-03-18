package service

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"praktika/dto"
	"praktika/model"
	"praktika/repository"
)

var (
	ErrUserNotFound    = errors.New("пользователь не найден")
	ErrInvalidPassword = errors.New("неверный пароль")
	ErrUserExists      = errors.New("пользователь уже существует")
)

// UserService — бизнес-логика для работы с пользователями.
type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// Authenticate проверяет логин/пароль и возвращает DTO пользователя.
func (s *UserService) Authenticate(req dto.LoginRequest) (*dto.UserResponse, error) {
	user, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidPassword
	}

	return toUserResponse(user), nil
}

// Register создаёт нового пользователя и возвращает его DTO.
func (s *UserService) Register(req dto.RegisterRequest) (*dto.UserResponse, error) {
	existing, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

// GetByUsername возвращает DTO пользователя по имени.
func (s *UserService) GetByUsername(username string) (*dto.UserResponse, error) {
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return toUserResponse(user), nil
}

// toUserResponse преобразует Entity → DTO (скрывает PasswordHash).
func toUserResponse(u *model.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		CreatedAt: u.CreatedAt,
	}
}
