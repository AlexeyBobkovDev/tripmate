package routes_transport_http

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// RouteResponse is the HTTP representation of a route.
type RouteResponse struct {
	Status domain.RouteStatus `json:"status" example:"generated"`

	CreatedAt time.Time `json:"created_at" example:"2026-10-28T12:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-10-28T12:00:00Z"`

	Days []domain.RouteDay `json:"days"`

	ID          int64 `json:"id" example:"1"`
	TripID      int64 `json:"owner_id" example:"1"`
	TripVersion int64 `json:"trip_version" example:"1"`
	Version     int64 `json:"version" example:"1"`
}
