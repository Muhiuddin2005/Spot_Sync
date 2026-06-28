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

type ReservationHandler struct {
	reservationService service.ReservationService
}

func NewReservationHandler(rs service.ReservationService) *ReservationHandler {
	return &ReservationHandler{reservationService: rs}
}

// getUserInfoFromContext safely extracts user_id and role from Echo context
func getUserInfoFromContext(c echo.Context) (uint, string) {
	userID := c.Get("user_id").(uint)
	role := c.Get("role").(string)
	return userID, role
}

func (h *ReservationHandler) CreateReservation(c echo.Context) error {
	userID, _ := getUserInfoFromContext(c)
	var req dto.CreateReservationRequest

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload syntax")
	}

	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	res, err := h.reservationService.CreateReservation(userID, req)
	if err != nil {
		if errors.Is(err, repository.ErrZoneFull) {
			return echo.NewHTTPError(http.StatusConflict, repository.ErrZoneFull.Error())
		}
		if errors.Is(err, repository.ErrZoneNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, repository.ErrZoneNotFound.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create reservation")
	}

	return c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Reservation confirmed successfully",
		Data:    res,
	})
}

func (h *ReservationHandler) GetMyReservations(c echo.Context) error {
	userID, _ := getUserInfoFromContext(c)

	reservations, err := h.reservationService.GetMyReservations(userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to fetch reservations")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "My reservations retrieved successfully",
		Data:    reservations,
	})
}

func (h *ReservationHandler) GetAllReservations(c echo.Context) error {
	reservations, err := h.reservationService.GetAllReservations()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to fetch all reservations")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "All system reservations retrieved successfully",
		Data:    reservations,
	})
}

func (h *ReservationHandler) CancelReservation(c echo.Context) error {
	userID, role := getUserInfoFromContext(c)

	idParam := c.Param("id")
	resID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid reservation ID")
	}

	err = h.reservationService.CancelReservation(uint(resID), userID, role)
	if err != nil {
		if errors.Is(err, repository.ErrReservationNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "Reservation not found")
		}
		if errors.Is(err, repository.ErrUnauthorizedCancel) {
			return echo.NewHTTPError(http.StatusForbidden, "You do not have permission to cancel this reservation")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to cancel reservation")
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Reservation cancelled successfully",
	})
}

// RegisterReservationRoutes wires the endpoints to the Echo instance
func RegisterReservationRoutes(e *echo.Echo, h *ReservationHandler, jwtService service.JWTService) {
	api := e.Group("/api/v1/reservations", AuthMiddleware(jwtService))

	api.POST("", h.CreateReservation)
	api.GET("/my-reservations", h.GetMyReservations)
	api.DELETE("/:id", h.CancelReservation)

	// Admin Only
	api.GET("", h.GetAllReservations, AdminMiddleware())
}
