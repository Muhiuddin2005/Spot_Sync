package models

import "time"

type Reservation struct {
	ID           uint        `gorm:"primaryKey;autoIncrement"`
	UserID       uint        `gorm:"not null"`
	User         User        `gorm:"foreignKey:UserID"`
	ZoneID       uint        `gorm:"not null"`
	Zone         ParkingZone `gorm:"foreignKey:ZoneID"`
	LicensePlate string      `gorm:"type:varchar(15);not null"`
	Status       string      `gorm:"default:'active';not null"` // 'active', 'completed', 'cancelled'
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
