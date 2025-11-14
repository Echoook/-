package model

import (
	"time"

	"gorm.io/gorm"
)

type File struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Name          string `gorm:"size:255"`
	Hash          string `gorm:"size:255;index"`
	CreatorID     uint
	CreatorDevice Device       `gorm:"foreignKey:CreatorDeviceID"`
	Devices       []Device     `gorm:"many2many:file_devices"`
	DevicePaths   []DevicePath `gorm:"many2many:file_device_paths"`
	Users         []User       `gorm:"many2many:file_users"`
	Shares        []Share
}
