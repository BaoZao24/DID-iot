package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username  string    `gorm:"size:64;uniqueIndex;not null"`
	Password  string    `gorm:"size:255;not null"`
	Email     string    `gorm:"size:255;not null"`
	Role      string    `gorm:"size:32;not null"`
	Devices   []*Device `gorm:"many2many:user_devices;"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.Role == "" {
		u.Role = "user"
	}
	return nil
}
