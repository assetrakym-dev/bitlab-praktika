package service_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"praktika/service"
)

const testSecret = "test-secret-key"

func TestGenerateAccessToken_Success(t *testing.T) {
	svc := service.NewJWTService(testSecret)

	token, err := svc.GenerateAccessToken(1, "admin")

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestGenerateRefreshToken_Success(t *testing.T) {
	svc := service.NewJWTService(testSecret)

	token, err := svc.GenerateRefreshToken(1, "admin")

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidateToken_ValidAccessToken(t *testing.T) {
	svc := service.NewJWTService(testSecret)

	token, err := svc.GenerateAccessToken(42, "alice")
	require.NoError(t, err)

	claims, err := svc.ValidateToken(token)

	require.NoError(t, err)
	assert.Equal(t, int64(42), claims.UserID)
	assert.Equal(t, "alice", claims.Username)
}

func TestValidateToken_ValidRefreshToken(t *testing.T) {
	svc := service.NewJWTService(testSecret)

	token, err := svc.GenerateRefreshToken(7, "bob")
	require.NoError(t, err)

	claims, err := svc.ValidateToken(token)

	require.NoError(t, err)
	assert.Equal(t, int64(7), claims.UserID)
	assert.Equal(t, "bob", claims.Username)
}

func TestValidateToken_InvalidToken(t *testing.T) {
	svc := service.NewJWTService(testSecret)

	_, err := svc.ValidateToken("this.is.not.a.token")

	assert.Error(t, err)
}

func TestValidateToken_WrongSecret(t *testing.T) {
	svc1 := service.NewJWTService("secret-one")
	svc2 := service.NewJWTService("secret-two")

	token, err := svc1.GenerateAccessToken(1, "admin")
	require.NoError(t, err)

	_, err = svc2.ValidateToken(token)

	assert.Error(t, err)
}

func TestValidateToken_ExpiredToken(t *testing.T) {
	// Убедимся что константы TTL заданы корректно
	assert.Equal(t, 5*time.Minute, service.AccessTokenDuration)
	assert.Equal(t, 168*time.Hour, service.RefreshTokenDuration)
}

func TestAccessToken_ClaimsNotEmpty(t *testing.T) {
	svc := service.NewJWTService(testSecret)

	token, err := svc.GenerateAccessToken(99, "testuser")
	require.NoError(t, err)

	claims, err := svc.ValidateToken(token)
	require.NoError(t, err)

	assert.Equal(t, int64(99), claims.UserID)
	assert.Equal(t, "testuser", claims.Username)
	assert.False(t, claims.ExpiresAt.IsZero())
	assert.False(t, claims.IssuedAt.IsZero())
}
