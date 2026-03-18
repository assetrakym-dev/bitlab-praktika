package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"praktika/apierror"
	"praktika/dto"
	"praktika/logger"
	"praktika/service"
)

type AuthHandler struct {
	userService *service.UserService
	jwtService  *service.JWTService
}

func NewAuthHandler(userService *service.UserService, jwtService *service.JWTService) *AuthHandler {
	return &AuthHandler{userService: userService, jwtService: jwtService}
}

// Login godoc
//
//	@Summary		Аутентификация пользователя
//	@Description	Принимает логин и пароль, возвращает JWT access token и refresh token
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.LoginRequest	true	"Данные для входа"
//	@Success		200		{object}	dto.TokenResponse
//	@Failure		400		{object}	apierror.APIError	"Некорректное тело запроса"
//	@Failure		401		{object}	apierror.APIError	"Неверный логин или пароль"
//	@Failure		500		{object}	apierror.APIError	"Внутренняя ошибка сервера"
//	@Router			/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	log := logger.Log

	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithError(err).Error("login: не удалось декодировать запрос")
		c.Error(apierror.New(http.StatusBadRequest, "некорректное тело запроса"))
		return
	}

	log.WithField("username", req.Username).Info("попытка входа")

	user, err := h.userService.Authenticate(req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) || errors.Is(err, service.ErrInvalidPassword) {
			log.WithField("username", req.Username).Error("login: неверные учётные данные")
			c.Error(apierror.New(http.StatusUnauthorized, "неверный логин или пароль"))
			return
		}
		log.WithError(err).Error("login: внутренняя ошибка при аутентификации")
		c.Error(apierror.ErrInternal)
		return
	}

	accessToken, err := h.jwtService.GenerateAccessToken(int64(user.ID), user.Username)
	if err != nil {
		log.WithError(err).Error("login: не удалось сгенерировать access token")
		c.Error(apierror.ErrInternal)
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(int64(user.ID), user.Username)
	if err != nil {
		log.WithError(err).Error("login: не удалось сгенерировать refresh token")
		c.Error(apierror.ErrInternal)
		return
	}

	log.WithField("username", user.Username).Info("вход выполнен успешно")

	c.JSON(http.StatusOK, dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
	})
}

// Refresh godoc
//
//	@Summary		Обновление токенов
//	@Description	Принимает refresh token, возвращает новую пару access + refresh токенов
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.RefreshRequest	true	"Refresh token"
//	@Success		200		{object}	dto.TokenResponse
//	@Failure		400		{object}	apierror.APIError	"Некорректное тело запроса"
//	@Failure		401		{object}	apierror.APIError	"Невалидный или просроченный refresh token"
//	@Failure		500		{object}	apierror.APIError	"Внутренняя ошибка сервера"
//	@Router			/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	log := logger.Log

	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithError(err).Error("refresh: не удалось декодировать запрос")
		c.Error(apierror.New(http.StatusBadRequest, "некорректное тело запроса"))
		return
	}

	claims, err := h.jwtService.ValidateToken(req.RefreshToken)
	if err != nil {
		log.WithError(err).Error("refresh: невалидный refresh token")
		c.Error(apierror.New(http.StatusUnauthorized, "невалидный или просроченный refresh token"))
		return
	}

	log.WithField("username", claims.Username).Info("обновление токенов")

	accessToken, err := h.jwtService.GenerateAccessToken(claims.UserID, claims.Username)
	if err != nil {
		log.WithError(err).Error("refresh: не удалось сгенерировать access token")
		c.Error(apierror.ErrInternal)
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(claims.UserID, claims.Username)
	if err != nil {
		log.WithError(err).Error("refresh: не удалось сгенерировать refresh token")
		c.Error(apierror.ErrInternal)
		return
	}

	c.JSON(http.StatusOK, dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
	})
}
