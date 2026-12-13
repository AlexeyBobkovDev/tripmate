package trips_transport_http

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// MealRequirementRequestDTO is the JSON representation of a meal requirement,
// with its duration expressed in minutes.
type MealRequirementRequestDTO struct {
	Type     domain.MealType   `json:"meal_type"  validate:"required,oneof=breakfast lunch dinner"  example:"breakfast"`
	Window   domain.TimeWindow `json:"window"`
	Budget   domain.Money      `json:"budget"`
	Duration int               `json:"duration_minutes"  validate:"required,min=1,max=1440" example:"60"`
}

// ToDomain converts the DTO into a domain.MealRequirement, turning the duration
// from minutes into a time.Duration.
func (mr *MealRequirementRequestDTO) ToDomain() domain.MealRequirement {
	return domain.MealRequirement{
		Type:     mr.Type,
		Window:   mr.Window,
		Duration: time.Duration(mr.Duration) * time.Minute,
		Budget:   mr.Budget,
	}
}
