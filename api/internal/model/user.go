package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Username string `gorm:"size:255;uniqueIndex"`
	Password string `gorm:"size:255"`

	Devices        []Device `gorm:"foreignKey:OwnerID"`
	Groups         []Group  `gorm:"many2many:group_members"`
	CreatedInvites []Invite `gorm:"foreignKey:CreatedByID"`
	UsedInvites    []Invite `gorm:"foreignKey:UsedByID"`
	Shares         []Share
	Files          []File       `gorm:"many2many:file_users"`
	Permissions    []Permission `gorm:"many2many:user_permissions;"`
}
