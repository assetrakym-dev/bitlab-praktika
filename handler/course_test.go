package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"praktika/handler"
	"praktika/middleware"
	"praktika/mocks"
	"praktika/model"
)

// setupCourseRouter создаёт Gin-роутер с ErrorHandler middleware для тестов CourseHandler.
func setupCourseRouter(courseRepo *mocks.CourseRepository, chapterRepo *mocks.ChapterRepository) *gin.Engine {
	h := handler.NewCourseHandler(courseRepo, chapterRepo)

	r := gin.New()
	r.Use(middleware.ErrorHandler())
	r.GET("/courses/:course_id", h.GetCourse)
	r.GET("/courses/:course_id/chapters/:chapter_id", h.GetChapter)
	return r
}

func getRequest(t *testing.T, r *gin.Engine, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	return rr
}

// --- Получение курса ---

func TestGetCourse_Found(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(1)).Return(&model.Course{Title: "Go для начинающих"}, nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/1")

	assert.Equal(t, http.StatusOK, rr.Code)

	var body map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Equal(t, "Go для начинающих", body["title"])
}

func TestGetCourse_SecondCourse(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(2)).Return(&model.Course{Title: "Продвинутый Go"}, nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/2")

	assert.Equal(t, http.StatusOK, rr.Code)

	var body map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Equal(t, "Продвинутый Go", body["title"])
}

func TestGetCourse_NotFound(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(999)).Return((*model.Course)(nil), nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/999")

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestGetCourse_InvalidID(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/abc")

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetCourse_ResponseIsJSON(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(1)).Return(&model.Course{Title: "Go для начинающих"}, nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/1")

	assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
}

// --- Получение главы ---

func TestGetChapter_Found(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(1)).Return(&model.Course{Title: "Go для начинающих"}, nil)
	chapterRepo.On("FindByIDAndCourseID", uint(1), uint(1)).Return(&model.Chapter{
		CourseID: 1,
		Title:    "Введение",
		Content:  "Первая глава",
	}, nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/1/chapters/1")

	assert.Equal(t, http.StatusOK, rr.Code)

	var body map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Equal(t, "Введение", body["title"])
}

func TestGetChapter_CourseNotFound(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(999)).Return((*model.Course)(nil), nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/999/chapters/1")

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestGetChapter_ChapterNotFound(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(1)).Return(&model.Course{Title: "Go для начинающих"}, nil)
	chapterRepo.On("FindByIDAndCourseID", uint(999), uint(1)).Return((*model.Chapter)(nil), nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/1/chapters/999")

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestGetChapter_InvalidCourseID(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/abc/chapters/1")

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetChapter_InvalidChapterID(t *testing.T) {
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/1/chapters/abc")

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetChapter_WrongCourseForChapter(t *testing.T) {
	// Глава 3 принадлежит курсу 2, поэтому GET /courses/1/chapters/3 → 404
	courseRepo := mocks.NewCourseRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	courseRepo.On("FindByID", uint(1)).Return(&model.Course{Title: "Go для начинающих"}, nil)
	chapterRepo.On("FindByIDAndCourseID", uint(3), uint(1)).Return((*model.Chapter)(nil), nil)

	rr := getRequest(t, setupCourseRouter(courseRepo, chapterRepo), "/courses/1/chapters/3")

	assert.Equal(t, http.StatusNotFound, rr.Code)
}
