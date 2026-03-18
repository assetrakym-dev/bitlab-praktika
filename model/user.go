package model

import "gorm.io/gorm"

// User — сущность пользователя в БД.
type User struct {
	gorm.Model                                          // id, created_at, updated_at, deleted_at
	Username     string `gorm:"uniqueIndex;not null" json:"username"`
	PasswordHash string `gorm:"not null"             json:"-"`
}
