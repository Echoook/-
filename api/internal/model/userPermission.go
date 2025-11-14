package model

import "time"

type UserPermission struct {
	ID           uint      `gorm:"primaryKey"`
	UserID       uint      `gorm:"index"`
	PermissionID uint      `gorm:"index"`
	GrantedAt    time.Time `gorm:"autoCreateTime"`
	RevokedAt    *time.Time

	User       User
	Permission Permission
}
