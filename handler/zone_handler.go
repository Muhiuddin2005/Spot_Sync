package handler

import (
	"errors"
	"net/http"
	"spotsync/dto"
	"spotsync/repository"
	"spotsync/service"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ZoneHandler struct {
	zoneService service.ZoneService
}

func NewZoneHandler(zoneService service.ZoneService) *ZoneHandler {
	return &ZoneHandler{zoneService: zoneService}
}

func (h *ZoneHandler) CreateZone(c echo.Context) error {
	var req dto.CreateZoneRequest

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload syntax")
	}

	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	res, err := h.zoneService.CreateZone(req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create parking zone")
	}

	return c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Parking zone created successfully",
		Data:    res,
	})
}

func (h *ZoneHandler) GetZones(c echo.Context) error {
	zones, err := h.zoneService.GetAllZones()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to fetch parking zones")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Parking zones retrieved successfully",
		Data:    zones,
	})
}

func (h *ZoneHandler) GetZoneByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid zone ID")
	}

	zone, err := h.zoneService.GetZoneByID(uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrZoneNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "Parking zone not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to retrieve parking zone")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Parking zone retrieved successfully",
		Data:    zone,
	})
}

func (h *ZoneHandler) UpdateZone(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid zone ID")
	}

	var req dto.CreateZoneRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload syntax")
	}

	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	res, err := h.zoneService.UpdateZone(uint(id), req)
	if err != nil {
		if errors.Is(err, repository.ErrZoneNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "Parking zone not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update parking zone")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Parking zone updated successfully",
		Data:    res,
	})
}

func (h *ZoneHandler) DeleteZone(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid zone ID")
	}

	err = h.zoneService.DeleteZone(uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrZoneNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "Parking zone not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to delete parking zone")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Parking zone deleted successfully",
	})
}

// RegisterZoneRoutes wires the endpoints to the Echo instance
func RegisterZoneRoutes(e *echo.Echo, h *ZoneHandler, jwtService service.JWTService) {
	api := e.Group("/api/v1/zones")

	// Public Routes
	api.GET("", h.GetZones)
	api.GET("/:id", h.GetZoneByID)

	// Admin Protected Routes
	api.POST("", h.CreateZone, AuthMiddleware(jwtService), AdminMiddleware())
	api.PUT("/:id", h.UpdateZone, AuthMiddleware(jwtService), AdminMiddleware())
	api.DELETE("/:id", h.DeleteZone, AuthMiddleware(jwtService), AdminMiddleware())
}
