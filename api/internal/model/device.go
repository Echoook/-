package model

import (
	"time"

	"gorm.io/gorm"
)

type Device struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Name    string `gorm:"size:255"`
	OwnerID uint
	Owner   User

	Paths []DevicePath
	Files []File `gorm:"many2many:file_devices"`
}
