package entities

import (
	"time"

	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	Priority    int       `json:"priority"`
	DueDate     time.Time `json:"due_date"`

	// Foreign key to associate Todo with User
	UserUUID string `json:"user_uuid" validate:"required"`
}
