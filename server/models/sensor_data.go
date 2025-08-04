package models

import (
	"time"

	"gorm.io/gorm"
)

type SensorData struct {
	gorm.Model
	DeviceID  string    `gorm:"size:64;index;not null"`
	DID       string    `gorm:"size:128;index;not null"`
	DataJSON  string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"index;not null"`
	Device    Device    `gorm:"foreignKey:DeviceID;references:DeviceID"`
}

func (sd *SensorData) BeforeCreate(tx *gorm.DB) error {
	if sd.CreatedAt.IsZero() {
		sd.CreatedAt = time.Now()
	}
	return nil
}
