package dto

import "time"

// LoginRequest — входные данные для логина.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RegisterRequest — входные данные для регистрации пользователя.
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// UserResponse — данные пользователя, возвращаемые клиенту.
// Поле PasswordHash намеренно отсутствует.
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// TokenResponse — ответ с парой токенов.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

// RefreshRequest — входные данные для обновления токена.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
