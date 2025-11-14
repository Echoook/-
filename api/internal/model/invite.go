package model

import "time"

type Invite struct {
	ID                uint `gorm:"primaryKey"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	PresharedPassword string `gorm:"size:255"`

	CreatedByID uint
	CreatedBy   User

	UsedByID *uint
	UsedBy   *User
}
