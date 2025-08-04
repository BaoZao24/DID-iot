package models

import (
	"time"

	"gorm.io/gorm"
)

type Device struct {
	gorm.Model
	DeviceID     string `gorm:"size:64;uniqueIndex;not null"`
	Name         string `gorm:"size:256;not null"`
	DID          string `gorm:"size:128;uniqueIndex;not null"`
	PublicKey    string `gorm:"size:32;not null"`
	Status       string `gorm:"size:32;not null"`
	LastActiveAt time.Time
	LastDataAt   time.Time
	Users        []*User `gorm:"many2many:user_devices;"`
	SensorData   []SensorData
}

func (d *Device) BeforeCreate(tx *gorm.DB) error {
	if d.Status == "" {
		d.Status = "active"
	}
	return nil
}
