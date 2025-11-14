package model

import (
	"time"

	"gorm.io/gorm"
)

type Group struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Name    string `gorm:"size:255;uniqueIndex"`
	OwnerID uint
	Owner   User
	Members []User `gorm:"many2many:group_members"`
	Shares  []Share
}
