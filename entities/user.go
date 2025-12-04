package entities

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        string         `gorm:"primaryKey" json:"uuid"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Username       string `gorm:"uniqueIndex" json:"username" validate:"required"`
	HashedPassword string `json:"hashed_password" validate:"required"`

	// One-to-many relationship with Todos
	Todos      []Todo     `gorm:"foreignKey:UserID;references:ID" json:"todos,omitempty"`
	Categories []Category `gorm:"foreignKey:UserID;references:ID" json:"categories,omitempty"`
}
