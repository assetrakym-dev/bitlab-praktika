// Package main — точка входа приложения Praktika API.
package main

import (
	"database/sql"
	"embed"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	httpSwagger "github.com/swaggo/http-swagger"

	"praktika/config"
	"praktika/db"
	_ "praktika/docs" // сгенерированная Swagger-документация
	"praktika/handler"
	"praktika/logger"
	"praktika/middleware"
	"praktika/repository"
	"praktika/service"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

//	@title			Praktika API
//	@version		1.0
//	@description	REST API для практики: аутентификация, курсы и главы.

//	@host		localhost:8080
//	@BasePath	/

//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Введите токен в формате: Bearer {token}

func main() {
	log := logger.Log

	_ = godotenv.Load()
	cfg := config.Load()

	database, err := db.Connect(cfg.DSN())
	if err != nil {
		log.WithError(err).Fatal("не удалось подключиться к БД")
	}
	log.Info("подключение к БД установлено")

	sqlDB, err := database.DB()
	if err != nil {
		log.WithError(err).Fatal("не удалось получить *sql.DB")
	}
	if err := runMigrations(sqlDB); err != nil {
		log.WithError(err).Fatal("миграции не прошли")
	}
	log.Info("миграции применены")

	userRepo := repository.NewUserRepository(database)
	courseRepo := repository.NewCourseRepository(database)
	chapterRepo := repository.NewChapterRepository(database)

	jwtService := service.NewJWTService(cfg.JWTSecret)
	userService := service.NewUserService(userRepo)
	authHandler := handler.NewAuthHandler(userService, jwtService)
	courseHandler := handler.NewCourseHandler(courseRepo, chapterRepo)

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery()) // перехватывает panic → 500
	r.Use(middleware.ErrorHandler())

	// Swagger UI
	r.GET("/swagger/*any", gin.WrapH(httpSwagger.WrapHandler))

	// Auth
	r.POST("/auth/login", authHandler.Login)
	r.POST("/auth/refresh", authHandler.Refresh)

	// Courses
	r.GET("/courses/:course_id", courseHandler.GetCourse)
	r.GET("/courses/:course_id/chapters/:chapter_id", courseHandler.GetChapter)

	// 404 для всех остальных маршрутов
	r.NoRoute(func(c *gin.Context) {
		log.WithField("path", c.Request.URL.Path).Debug("маршрут не найден")
		c.JSON(404, gin.H{"error": gin.H{"code": 404, "message": "ресурс не найден"}})
	})

	log.Info("сервер запущен на :8080")
	log.Info("Swagger UI: http://localhost:8080/swagger/index.html")
	if err := r.Run(":8080"); err != nil {
		log.WithError(err).Fatal("сервер завершился с ошибкой")
	}
}

func runMigrations(sqlDB *sql.DB) error {
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(sqlDB, "migrations")
}
