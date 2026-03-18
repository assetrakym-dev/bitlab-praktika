package model

import "gorm.io/gorm"

// Course — модель курса.
type Course struct {
	gorm.Model
	Title    string    `gorm:"not null"       json:"title"`
	Chapters []Chapter `gorm:"foreignKey:CourseID" json:"chapters,omitempty"`
}

// Chapter — модель главы курса.
type Chapter struct {
	gorm.Model
	CourseID uint   `gorm:"not null;index"  json:"course_id"`
	Title    string `gorm:"not null"        json:"title"`
	Content  string `gorm:"not null;default:''" json:"content"`
}
