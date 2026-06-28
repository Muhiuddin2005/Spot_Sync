package repository

import (
	"errors"
	"spotsync/models"

	"gorm.io/gorm"
)

var ErrZoneNotFound = errors.New("parking zone not found")

// ZoneWithAvailability is a custom struct to capture the GORM query result
type ZoneWithAvailability struct {
	models.ParkingZone
	AvailableSpots int
}

type ZoneRepository interface {
	CreateZone(zone *models.ParkingZone) error
	GetAllZones() ([]ZoneWithAvailability, error)
	GetZoneByID(id uint) (*ZoneWithAvailability, error)
	UpdateZone(zone *models.ParkingZone) error
	DeleteZone(id uint) error
}

type zoneRepository struct {
	db *gorm.DB
}

func NewZoneRepository(db *gorm.DB) ZoneRepository {
	return &zoneRepository{db: db}
}

func (r *zoneRepository) CreateZone(zone *models.ParkingZone) error {
	return r.db.Create(zone).Error
}

func (r *zoneRepository) GetAllZones() ([]ZoneWithAvailability, error) {
	var zones []ZoneWithAvailability

	// Subquery to count active reservations for a given zone
	subQuery := r.db.Table("reservations").
		Select("count(id)").
		Where("zone_id = parking_zones.id AND status = 'active'")

	err := r.db.Table("parking_zones").
		Select("parking_zones.*, (parking_zones.total_capacity - (?)) as available_spots", subQuery).
		Find(&zones).Error

	return zones, err
}

func (r *zoneRepository) GetZoneByID(id uint) (*ZoneWithAvailability, error) {
	var zone ZoneWithAvailability

	subQuery := r.db.Table("reservations").
		Select("count(id)").
		Where("zone_id = parking_zones.id AND status = 'active'")

	err := r.db.Table("parking_zones").
		Select("parking_zones.*, (parking_zones.total_capacity - (?)) as available_spots", subQuery).
		Where("parking_zones.id = ?", id).
		First(&zone).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrZoneNotFound
		}
		return nil, err
	}

	return &zone, nil
}

func (r *zoneRepository) UpdateZone(zone *models.ParkingZone) error {
	return r.db.Save(zone).Error
}

func (r *zoneRepository) DeleteZone(id uint) error {
	result := r.db.Delete(&models.ParkingZone{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrZoneNotFound
	}
	return nil
}
