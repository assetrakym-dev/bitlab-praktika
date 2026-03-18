package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"praktika/apierror"
)

// ErrorHandler — Gin middleware централизованной обработки ошибок.
//
// Схема работы:
//  1. Хендлер при ошибке вызывает c.Error(err) и return.
//  2. После c.Next() middleware смотрит на c.Errors.
//  3. Если ошибка типа *apierror.APIError — отвечает её кодом.
//  4. Иначе — 500 Internal Server Error.
//  5. Паника перехватывается через gin.Recovery() в main.go.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		var apiErr *apierror.APIError
		if errors.As(err, &apiErr) {
			c.JSON(apiErr.Code, gin.H{"error": apiErr})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": apierror.ErrInternal})
		}
	}
}
