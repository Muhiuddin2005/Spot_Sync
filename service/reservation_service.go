package service

import (
	"spotsync/dto"
	"spotsync/models"
	"spotsync/repository"
)

type ReservationService interface {
	CreateReservation(userID uint, req dto.CreateReservationRequest) (*dto.ReservationResponse, error)
	GetMyReservations(userID uint) ([]dto.ReservationResponse, error)
	GetAllReservations() ([]dto.ReservationResponse, error)
	CancelReservation(reservationID uint, userID uint, role string) error
}

type reservationService struct {
	repo repository.ReservationRepository
}

func NewReservationService(repo repository.ReservationRepository) ReservationService {
	return &reservationService{repo: repo}
}

func (s *reservationService) CreateReservation(userID uint, req dto.CreateReservationRequest) (*dto.ReservationResponse, error) {
	res, err := s.repo.CreateReservation(userID, req.ZoneID, req.LicensePlate)
	if err != nil {
		return nil, err
	}

	return &dto.ReservationResponse{
		ID:           res.ID,
		UserID:       res.UserID,
		ZoneID:       res.ZoneID,
		LicensePlate: res.LicensePlate,
		Status:       res.Status,
		CreatedAt:    res.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:    res.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *reservationService) GetMyReservations(userID uint) ([]dto.ReservationResponse, error) {
	reservations, err := s.repo.GetReservationsByUserID(userID)
	if err != nil {
		return nil, err
	}
	return mapReservationsToDTO(reservations), nil
}

func (s *reservationService) GetAllReservations() ([]dto.ReservationResponse, error) {
	reservations, err := s.repo.GetAllReservations()
	if err != nil {
		return nil, err
	}
	return mapReservationsToDTO(reservations), nil
}

func (s *reservationService) CancelReservation(reservationID uint, userID uint, role string) error {
	return s.repo.CancelReservation(reservationID, userID, role)
}

// mapReservationsToDTO is a helper that maps database models to DTOs
func mapReservationsToDTO(reservations []models.Reservation) []dto.ReservationResponse {
	var responses []dto.ReservationResponse
	for _, res := range reservations {
		var zoneBrief *dto.ZoneBrief
		if res.Zone.ID != 0 {
			zoneBrief = &dto.ZoneBrief{
				ID:   res.Zone.ID,
				Name: res.Zone.Name,
				Type: res.Zone.Type,
			}
		}

		var userBrief *dto.UserBrief
		if res.User.ID != 0 {
			userBrief = &dto.UserBrief{
				ID:    res.User.ID,
				Name:  res.User.Name,
				Email: res.User.Email,
				Role:  res.User.Role,
			}
		}

		responses = append(responses, dto.ReservationResponse{
			ID:           res.ID,
			UserID:       res.UserID,
			LicensePlate: res.LicensePlate,
			Status:       res.Status,
			Zone:         zoneBrief,
			User:         userBrief,
			CreatedAt:    res.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:    res.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return responses
}
