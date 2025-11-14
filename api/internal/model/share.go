package model

import (
	"time"
)

type Share struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	FileID    uint
	File      File
	UserID    *uint
	User      *User
	GroupID   *uint
	Group     *Group
}
