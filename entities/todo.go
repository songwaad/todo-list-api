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
	UserID     string   `gorm:"index" json:"user_id" validate:"required"`
	User       User     `gorm:"foreignKey:UserID;references:ID"`
	CategoryID uint     `gorm:"index" json:"category_id,omitempty"`
	Category   Category `gorm:"foreignKey:CategoryID;references:ID"`
}
