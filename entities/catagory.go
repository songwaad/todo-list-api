package entities

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name string `json:"name" validate:"required"`

	// Foreign key to associate Category with Todo
	TodoID uint `json:"todo_id,omitempty"`
}
