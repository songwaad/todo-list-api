package entities

import "gorm.io/gorm"

type User struct {
	ID        string         `gorm:"primaryKey" json:"uuid"`
	CreatedAt int64          `json:"created_at"`
	UpdatedAt int64          `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Username       string `gorm:"uniqueIndex" json:"username" validate:"required"`
	HashedPassword string `json:"hashed_password" validate:"required"`

	// One-to-many relationship with Todos
	Todos      []Todo     `json:"todos,omitempty"`
	Categories []Category `json:"categories,omitempty"`
}
