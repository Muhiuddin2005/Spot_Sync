package models

import "time"

type ParkingZone struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	Name          string    `gorm:"not null"`
	Type          string    `gorm:"not null"` // 'general', 'ev_charging', 'covered'
	TotalCapacity int       `gorm:"not null"`
	PricePerHour  float64   `gorm:"type:decimal(10,2);not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
