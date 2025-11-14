package model

import (
	"time"
)

type DevicePath struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Path     string `gorm:"size:1024"`
	DeviceID uint
	Device   Device
	Files    []File `gorm:"many2many:file_device_paths"`
}
