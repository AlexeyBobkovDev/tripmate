package trips_transport_http

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// TripResponse is the HTTP representation of a trip.
type TripResponse struct {
	StartDate time.Time `json:"start_date" example:"2026-11-14T00:00:00Z"`
	EndDate   time.Time `json:"end_date" example:"2026-11-14T23:00:00Z"`

	CreatedAt time.Time `json:"created_at" example:"2026-10-28T12:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-10-28T12:00:00Z"`

	DailySchedule domain.DailySchedule `json:"daily_schedule"`

	Budget    domain.Money      `json:"budget"`
	Interests []domain.Interest `json:"interests"`
	TimeZone  string            `json:"time_zone" example:"Europe/Moscow"`

	DeletedAt *time.Time `json:"deleted_at,omitempty" example:""`

	Name         string `json:"name" example:"Walk around Moscow"`
	PlanningArea string `json:"planning_area" example:"Moscow"`

	MealRequirements []domain.MealRequirement `json:"meal_requirements"`

	StartCoordinates domain.Coordinates `json:"start_location"`

	ID      int64 `json:"id" example:"1"`
	OwnerID int64 `json:"owner_id" example:"1"`
	Version int64 `json:"version" example:"1"`
}
