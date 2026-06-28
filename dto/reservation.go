package dto

type CreateReservationRequest struct {
	ZoneID       uint   `json:"zone_id" validate:"required"`
	LicensePlate string `json:"license_plate" validate:"required,max=15"`
}

type ZoneBrief struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type UserBrief struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type ReservationResponse struct {
	ID           uint       `json:"id"`
	UserID       uint       `json:"user_id"`
	ZoneID       uint       `json:"zone_id,omitempty"`
	LicensePlate string     `json:"license_plate"`
	Status       string     `json:"status"`
	Zone         *ZoneBrief `json:"zone,omitempty"` // Included when preloading
	User         *UserBrief `json:"user,omitempty"` // Included when preloading
	CreatedAt    string     `json:"created_at"`
	UpdatedAt    string     `json:"updated_at"`
}
