package trips_transport_http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	core_consts "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/consts"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_http_request "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/request"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
	core_utils "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/utils"
)

// CreateTripRequest is the JSON body for creating a trip.
type CreateTripRequest struct {
	Name string `json:"name"           validate:"required,min=1,max=100"       example:"Walk around Moscow"`

	PlanningArea string `json:"planning_area"  validate:"required,min=1,max=100"       example:"Moscow"`

	StartDate string `json:"start_date"     validate:"required,datetime=2006-01-02" example:"2027-03-04"`
	EndDate   string `json:"end_date"       validate:"required,datetime=2006-01-02" example:"2027-03-04"`

	DailySchedule    domain.DailySchedule        `json:"daily_schedule"       validate:"required"`
	MealRequirements []MealRequirementRequestDTO `json:"meal_requirements"    validate:"required,dive"`

	Interests []domain.Interest `json:"interests"      validate:"required,min=1"`

	TimeZone string `json:"time_zone"      validate:"required"                     example:"Europe/Moscow"`

	Budget domain.Money `json:"budget"         validate:"required"`

	StartCoordinates domain.Coordinates `json:"start_location" validate:"required"`
}

// Validate checks that the start and end dates use the 2006-01-02 layout. It
// returns ErrNilCreateTripRequest for a nil receiver, ErrInvalidTripStartDate,
// or ErrInvalidTripEndDate.
func (request *CreateTripRequest) Validate() error {
	if request == nil {
		return core_errors.ErrNilCreateTripRequest
	}
	if _, err := time.Parse(core_consts.Layout, request.StartDate); err != nil {
		return core_errors.ErrInvalidTripStartDate
	}
	if _, err := time.Parse(core_consts.Layout, request.EndDate); err != nil {
		return core_errors.ErrInvalidTripEndDate
	}

	return nil
}

// CreateTrip handles POST /trips/{ownerID}. It responds 201 with the created
// trip, or an error status (400, 409, or 500) with an ErrorResponse body.
//
// CreateTrip godoc
//
//	@Summary		Create Trip
//	@Description	Creates a new trip
//	@ID				create-trip
//	@Tags			trips
//	@Accept			json
//	@Produce		json
//	@Param			ownerID	path		int									true	"OwnerID ID"
//	@Param			request	body		CreateTripRequest					true	"Trip data"
//	@Success		201		{object}	TripResponse						"Created trip"
//	@Failure		400		{object}	core_http_response.ErrorResponse	"Invalid trip data"
//	@Failure		409		{object}	core_http_response.ErrorResponse	"Conflict"
//	@Failure		500		{object}	core_http_response.ErrorResponse	"Internal Server Error"
//	@Router			/trips/{ownerID} [post]
func (h *TripsHTTPHandler) CreateTrip(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(rw, logger)

	ownerID, err := strconv.ParseInt(core_utils.GetPathParam(r, OwnerIDParam), 10, 64)
	if err != nil {
		responseHandler.ErrorResponse(
			errors.Join(err, core_errors.ErrBadRequest),
			"Bad Request",
		)
		return
	}
	if ownerID <= 0 {
		responseHandler.ErrorResponse(
			core_errors.ErrBadRequest,
			"ownerID must be greater than zero",
		)
		return
	}

	var request CreateTripRequest
	if err = core_http_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed decode request",
		)
		return
	}

	tripDomain, err := createTripDomainFromDTO(request)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to parse birthdate",
		)
		return
	}

	response, err := h.tripsService.CreateTrip(ctx, ownerID, tripDomain)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to create trip",
		)
		return
	}

	tripResponse := tripDTOFromDomain(response)
	responseHandler.JSONResponse(
		http.StatusCreated,
		tripResponse,
	)
}

// createTripDomainFromDTO converts a validated request into a domain.TripCreate.
// It returns ErrInvalidTripStartDate or ErrInvalidTripEndDate when a date cannot
// be parsed.
func createTripDomainFromDTO(dto CreateTripRequest) (*domain.TripCreate, error) {
	startDate, err := time.Parse(core_consts.Layout, dto.StartDate)
	if err != nil {
		return nil, core_errors.ErrInvalidTripStartDate
	}
	endDate, err := time.Parse(core_consts.Layout, dto.EndDate)
	if err != nil {
		return nil, core_errors.ErrInvalidTripEndDate
	}
	var mealRequirements []domain.MealRequirement
	for _, mealRequirement := range dto.MealRequirements {
		mealRequirements = append(mealRequirements, mealRequirement.ToDomain())
	}

	return domain.NewTripCreate(
		dto.Name,
		dto.PlanningArea,
		dto.StartCoordinates,
		startDate,
		endDate,
		dto.DailySchedule,
		mealRequirements,
		dto.Budget,
		dto.Interests,
		dto.TimeZone,
	), nil
}
