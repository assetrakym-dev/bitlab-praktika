package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"praktika/apierror"
	"praktika/logger"
	"praktika/repository"
)

// CourseHandler — хендлеры для курсов и глав.
type CourseHandler struct {
	courseRepo  repository.CourseRepository
	chapterRepo repository.ChapterRepository
}

func NewCourseHandler(courseRepo repository.CourseRepository, chapterRepo repository.ChapterRepository) *CourseHandler {
	return &CourseHandler{courseRepo: courseRepo, chapterRepo: chapterRepo}
}

// GetCourse godoc
//
//	@Summary		Получить курс по ID
//	@Description	Возвращает информацию о курсе. Если курс не найден — 404.
//	@Tags			courses
//	@Produce		json
//	@Param			course_id	path		int	true	"ID курса"
//	@Success		200			{object}	model.Course
//	@Failure		400			{object}	apierror.APIError	"Некорректный ID"
//	@Failure		404			{object}	apierror.APIError	"Курс не найден"
//	@Failure		500			{object}	apierror.APIError	"Внутренняя ошибка сервера"
//	@Router			/courses/{course_id} [get]
func (h *CourseHandler) GetCourse(c *gin.Context) {
	log := logger.Log

	idStr := c.Param("course_id")
	log.WithField("id", idStr).Debug("запрос курса")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.WithField("id", idStr).Error("GetCourse: некорректный ID")
		c.Error(apierror.New(http.StatusBadRequest, "некорректный ID курса"))
		return
	}

	course, err := h.courseRepo.FindByID(uint(id))
	if err != nil {
		log.WithError(err).Error("GetCourse: ошибка БД")
		c.Error(apierror.ErrInternal)
		return
	}
	if course == nil {
		log.WithField("course_id", id).Error("GetCourse: курс не найден")
		c.Error(apierror.New(http.StatusNotFound, "курс не найден"))
		return
	}

	log.WithField("course_id", id).Debug("курс найден")
	c.JSON(http.StatusOK, course)
}

// GetChapter godoc
//
//	@Summary		Получить главу курса
//	@Description	Возвращает главу по ID курса и ID главы. Если курс или глава не найдены — 404.
//	@Tags			courses
//	@Produce		json
//	@Param			course_id	path		int	true	"ID курса"
//	@Param			chapter_id	path		int	true	"ID главы"
//	@Success		200			{object}	model.Chapter
//	@Failure		400			{object}	apierror.APIError	"Некорректный ID"
//	@Failure		404			{object}	apierror.APIError	"Курс или глава не найдены"
//	@Failure		500			{object}	apierror.APIError	"Внутренняя ошибка сервера"
//	@Router			/courses/{course_id}/chapters/{chapter_id} [get]
func (h *CourseHandler) GetChapter(c *gin.Context) {
	log := logger.Log

	log.Info("запрос главы курса")

	courseID, err := strconv.Atoi(c.Param("course_id"))
	if err != nil {
		log.WithField("course_id", c.Param("course_id")).Error("GetChapter: некорректный ID курса")
		c.Error(apierror.New(http.StatusBadRequest, "некорректный ID курса"))
		return
	}

	chapterID, err := strconv.Atoi(c.Param("chapter_id"))
	if err != nil {
		log.WithField("chapter_id", c.Param("chapter_id")).Error("GetChapter: некорректный ID главы")
		c.Error(apierror.New(http.StatusBadRequest, "некорректный ID главы"))
		return
	}

	log.WithFields(map[string]any{
		"course_id":  courseID,
		"chapter_id": chapterID,
	}).Debug("запрос главы курса")

	// Проверяем существование курса
	course, err := h.courseRepo.FindByID(uint(courseID))
	if err != nil {
		log.WithError(err).Error("GetChapter: ошибка БД при поиске курса")
		c.Error(apierror.ErrInternal)
		return
	}
	if course == nil {
		log.WithField("course_id", courseID).Error("GetChapter: курс не найден")
		c.Error(apierror.New(http.StatusNotFound, "курс не найден"))
		return
	}

	chapter, err := h.chapterRepo.FindByIDAndCourseID(uint(chapterID), uint(courseID))
	if err != nil {
		log.WithError(err).Error("GetChapter: ошибка БД при поиске главы")
		c.Error(apierror.ErrInternal)
		return
	}
	if chapter == nil {
		log.WithFields(map[string]any{
			"course_id":  courseID,
			"chapter_id": chapterID,
		}).Error("GetChapter: глава не найдена")
		c.Error(apierror.New(http.StatusNotFound, "глава не найдена"))
		return
	}

	log.WithFields(map[string]any{
		"course_id":  courseID,
		"chapter_id": chapterID,
	}).Debug("глава найдена")
	c.JSON(http.StatusOK, chapter)
}
