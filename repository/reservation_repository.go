package repository

import (
	"errors"
	"spotsync/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrZoneFull            = errors.New("parking zone is at full capacity")
	ErrReservationNotFound = errors.New("reservation not found")
	ErrUnauthorizedCancel  = errors.New("you do not have permission to cancel this reservation")
)

type ReservationRepository interface {
	CreateReservation(userID uint, zoneID uint, licensePlate string) (*models.Reservation, error)
	GetReservationsByUserID(userID uint) ([]models.Reservation, error)
	GetAllReservations() ([]models.Reservation, error)
	CancelReservation(reservationID uint, userID uint, role string) error
}

type reservationRepository struct {
	db *gorm.DB
}

func NewReservationRepository(db *gorm.DB) ReservationRepository {
	return &reservationRepository{db: db}
}

func (r *reservationRepository) CreateReservation(userID uint, zoneID uint, licensePlate string) (*models.Reservation, error) {
	var reservation models.Reservation

	// Start a Database Transaction
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var zone models.ParkingZone

		// 1. Lock the row! (SELECT ... FOR UPDATE)
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zone, zoneID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrZoneNotFound
			}
			return err
		}

		// 2. Count active reservations for this zone
		var activeCount int64
		if err := tx.Model(&models.Reservation{}).
			Where("zone_id = ? AND status = 'active'", zoneID).
			Count(&activeCount).Error; err != nil {
			return err
		}

		// 3. Check capacity
		if activeCount >= int64(zone.TotalCapacity) {
			return ErrZoneFull
		}

		// 4. Create reservation
		reservation = models.Reservation{
			UserID:       userID,
			ZoneID:       zoneID,
			LicensePlate: licensePlate,
			Status:       "active",
		}

		if err := tx.Create(&reservation).Error; err != nil {
			return err
		}

		return nil // Commits the transaction and releases the lock
	})

	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

func (r *reservationRepository) GetReservationsByUserID(userID uint) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Preload("Zone").Where("user_id = ?", userID).Find(&reservations).Error
	return reservations, err
}

func (r *reservationRepository) GetAllReservations() ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Preload("User").Preload("Zone").Find(&reservations).Error
	return reservations, err
}

func (r *reservationRepository) CancelReservation(reservationID uint, userID uint, role string) error {
	var reservation models.Reservation

	if err := r.db.First(&reservation, reservationID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrReservationNotFound
		}
		return err
	}

	// Only the owner or an admin can cancel
	if reservation.UserID != userID && role != "admin" {
		return ErrUnauthorizedCancel
	}

	// Update status to 'cancelled'
	reservation.Status = "cancelled"
	return r.db.Save(&reservation).Error
}
