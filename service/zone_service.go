package service

import (
	"spotsync/dto"
	"spotsync/models"
	"spotsync/repository"
)

type ZoneService interface {
	CreateZone(req dto.CreateZoneRequest) (*dto.ParkingZoneResponse, error)
	GetAllZones() ([]dto.ParkingZoneResponse, error)
	GetZoneByID(id uint) (*dto.ParkingZoneResponse, error)
	UpdateZone(id uint, req dto.CreateZoneRequest) (*dto.ParkingZoneResponse, error)
	DeleteZone(id uint) error
}

type zoneService struct {
	repo repository.ZoneRepository
}

func NewZoneService(repo repository.ZoneRepository) ZoneService {
	return &zoneService{repo: repo}
}

func (s *zoneService) CreateZone(req dto.CreateZoneRequest) (*dto.ParkingZoneResponse, error) {
	zone := models.ParkingZone{
		Name:          req.Name,
		Type:          req.Type,
		TotalCapacity: req.TotalCapacity,
		PricePerHour:  req.PricePerHour,
	}

	if err := s.repo.CreateZone(&zone); err != nil {
		return nil, err
	}

	return &dto.ParkingZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zone.TotalCapacity, // Initial available spots = total capacity
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:      zone.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *zoneService) GetAllZones() ([]dto.ParkingZoneResponse, error) {
	zones, err := s.repo.GetAllZones()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ParkingZoneResponse, len(zones))
	for i, zone := range zones {
		responses[i] = dto.ParkingZoneResponse{
			ID:             zone.ID,
			Name:           zone.Name,
			Type:           zone.Type,
			TotalCapacity:  zone.TotalCapacity,
			AvailableSpots: zone.AvailableSpots,
			PricePerHour:   zone.PricePerHour,
			CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:      zone.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	return responses, nil
}

func (s *zoneService) GetZoneByID(id uint) (*dto.ParkingZoneResponse, error) {
	zone, err := s.repo.GetZoneByID(id)
	if err != nil {
		return nil, err
	}

	return &dto.ParkingZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zone.AvailableSpots,
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:      zone.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *zoneService) UpdateZone(id uint, req dto.CreateZoneRequest) (*dto.ParkingZoneResponse, error) {
	zoneWithAvail, err := s.repo.GetZoneByID(id)
	if err != nil {
		return nil, err
	}

	zone := zoneWithAvail.ParkingZone
	zone.Name = req.Name
	zone.Type = req.Type
	zone.TotalCapacity = req.TotalCapacity
	zone.PricePerHour = req.PricePerHour

	if err := s.repo.UpdateZone(&zone); err != nil {
		return nil, err
	}

	return &dto.ParkingZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zoneWithAvail.AvailableSpots + (zone.TotalCapacity - zoneWithAvail.TotalCapacity),
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:      zone.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *zoneService) DeleteZone(id uint) error {
	return s.repo.DeleteZone(id)
}
