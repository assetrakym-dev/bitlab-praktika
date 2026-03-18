package repository

import (
	"errors"

	"gorm.io/gorm"

	"praktika/model"
)

// CourseRepository — интерфейс для работы с курсами в БД.
type CourseRepository interface {
	FindByID(id uint) (*model.Course, error)
}

// ChapterRepository — интерфейс для работы с главами в БД.
type ChapterRepository interface {
	FindByIDAndCourseID(chapterID, courseID uint) (*model.Chapter, error)
}

type courseRepository struct {
	db *gorm.DB
}

type chapterRepository struct {
	db *gorm.DB
}

func NewCourseRepository(db *gorm.DB) CourseRepository {
	return &courseRepository{db: db}
}

func NewChapterRepository(db *gorm.DB) ChapterRepository {
	return &chapterRepository{db: db}
}

func (r *courseRepository) FindByID(id uint) (*model.Course, error) {
	var course model.Course
	err := r.db.First(&course, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &course, err
}

func (r *chapterRepository) FindByIDAndCourseID(chapterID, courseID uint) (*model.Chapter, error) {
	var chapter model.Chapter
	err := r.db.Where("id = ? AND course_id = ?", chapterID, courseID).First(&chapter).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &chapter, err
}
