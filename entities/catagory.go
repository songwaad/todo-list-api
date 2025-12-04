package entities

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name string `json:"name" validate:"required"`

	// Foreign key to associate Category with User
	UserID string `gorm:"index" json:"user_id" validate:"required"`
	User   User   `gorm:"foreignKey:UserID;references:ID" json:"-"`
}
