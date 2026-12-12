package transport_grpc_generate_route

import (
	"testing"
	"time"

	"buf.build/go/protovalidate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

func TestConvertRouteDomainToDTO_UnknownStatus(t *testing.T) {
	response := convertRouteDomainToDTO(&domain.Route{Status: domain.RouteStatus("unknown")})

	require.NotNil(t, response)
	assert.Equal(t, route_generator_api_v1.RouteStatus_ROUTE_STATUS_UNSPECIFIED, response.Status)
}

func TestConvertStopFromDomainToDTO_AllFields(t *testing.T) {
	websiteURL := "https://example.com"
	phone := "+7-900-000-00-00"
	date := time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC)
	stop := domain.RouteStop{
		PlaceID:              5,
		Position:             2,
		Name:                 "Museum",
		Description:          "Art museum",
		Categories:           []domain.Category{domain.CategoryMuseum, domain.Category("unknown")},
		Interests:            []domain.Interest{domain.InterestHistory, domain.Interest("unknown")},
		Address:              "Museum st.",
		WebsiteURL:           &websiteURL,
		Phone:                &phone,
		VisitDurationMinutes: 45,
		OpeningHoursStatus:   domain.OpeningHoursStatusUnrestricted,
		WorkingHours: []domain.WorkingHours{
			{
				Date:    date,
				OpensAt: new(9), ClosesAt: new(18),
			},
			{
				Date:     date.AddDate(0, 0, 1),
				IsClosed: true,
			},
		},
		Coordinates:   domain.Coordinates{Latitude: 56.1, Longitude: 44.2},
		ArrivalTime:   date.Add(9 * time.Hour),
		DepartureTime: date.Add(10 * time.Hour),
	}

	converted := convertStopFromDomainToDTO(stop)

	require.NotNil(t, converted)
	assert.Equal(t, int64(5), converted.GetPlaceId())
	assert.Equal(t, int64(2), converted.GetPosition())
	assert.Equal(t, "Museum", converted.GetName())
	assert.Equal(t, "Art museum", converted.GetDescription())
	assert.Equal(t, []route_generator_api_v1.Category{
		route_generator_api_v1.Category_CATEGORY_MUSEUM,
		route_generator_api_v1.Category_CATEGORY_UNSPECIFIED,
	}, converted.GetCategories())
	assert.Equal(t, []route_generator_api_v1.Interest{
		route_generator_api_v1.Interest_INTEREST_HISTORY,
		route_generator_api_v1.Interest_INTEREST_UNSPECIFIED,
	}, converted.GetInterests())
	assert.Equal(t, "Museum st.", converted.GetAddress())
	require.NotNil(t, converted.GetWebsiteUrl())
	assert.Equal(t, websiteURL, converted.GetWebsiteUrl())
	require.NotNil(t, converted.GetPhone())
	assert.Equal(t, phone, converted.GetPhone())
	assert.Equal(t, int64(45), converted.GetVisitDurationMinutes())
	assert.Equal(t, route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_UNRESTRICTED, converted.GetOpeningHoursStatus())
	require.Len(t, converted.GetWorkingHours(), 2)
	assert.Equal(t, timestamppb.New(date), converted.GetWorkingHours()[0].GetDate())
	assert.Equal(t, int64(9), converted.GetWorkingHours()[0].GetOpensAt())
	assert.Equal(t, int64(18), converted.GetWorkingHours()[0].GetClosesAt())
	// A closed day must be preserved instead of being dropped from the
	// repeated field: clients need to know that the place does not open.
	closed := converted.GetWorkingHours()[1]
	require.NotNil(t, closed)
	assert.True(t, closed.GetIsClosed())
	assert.Equal(t, timestamppb.New(date.AddDate(0, 0, 1)), closed.GetDate())
	assert.Nil(t, closed.OpensAt)
	assert.Nil(t, closed.ClosesAt)
	assert.InDelta(t, 56.1, converted.GetCoordinates().GetLatitude(), 1e-6)
	assert.InDelta(t, 44.2, converted.GetCoordinates().GetLongitude(), 1e-6)
	require.NotNil(t, converted.GetArrivalTime())
	require.NotNil(t, converted.GetDepartureTime())
}

func TestConvertStopFromDomainToDTO_AllOpeningHoursStatuses(t *testing.T) {
	tests := []struct {
		name   string
		status domain.OpeningHoursStatus
		want   route_generator_api_v1.OpeningHoursStatus
	}{
		{
			name:   "known",
			status: domain.OpeningHoursStatusKnown,
			want:   route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_KNOWN,
		},
		{
			name:   "unrestricted",
			status: domain.OpeningHoursStatusUnrestricted,
			want:   route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_UNRESTRICTED,
		},
		{
			name:   "unknown",
			status: domain.OpeningHoursStatusUnknown,
			want:   route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_UNKNOWN,
		},
		{
			name:   "unmapped",
			status: domain.OpeningHoursStatus("other"),
			want:   route_generator_api_v1.OpeningHoursStatus_OPENING_HOURS_STATUS_UNSPECIFIED,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			converted := convertStopFromDomainToDTO(domain.RouteStop{OpeningHoursStatus: tt.status})
			assert.Equal(t, tt.want, converted.GetOpeningHoursStatus())
		})
	}
}

func TestConvertLegFromDomainToDTO_AllTravelModes(t *testing.T) {
	tests := []struct {
		name string
		mode domain.TravelMode
		want route_generator_api_v1.TravelMode
	}{
		{name: "walking", mode: domain.TravelModeWalking, want: route_generator_api_v1.TravelMode_TRAVEL_MODE_WALKING},
		{name: "cycling", mode: domain.TravelModeCycling, want: route_generator_api_v1.TravelMode_TRAVEL_MODE_CYCLING},
		{name: "driving", mode: domain.TravelModeDriving, want: route_generator_api_v1.TravelMode_TRAVEL_MODE_DRIVING},
		{name: "transit", mode: domain.TravelModeTransit, want: route_generator_api_v1.TravelMode_TRAVEL_MODE_TRANSIT},
		{name: "unmapped", mode: domain.TravelMode("other"), want: route_generator_api_v1.TravelMode_TRAVEL_MODE_UNSPECIFIED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			converted := convertLegFromDomainToDTO(domain.RouteLeg{TravelMode: tt.mode})
			assert.Equal(t, tt.want, converted.GetTravelMode())
		})
	}
}

// contractValidStop returns a stop whose fields are all inside the buf.validate
// rules published for api.v1.RouteStop, so that a single violation is visible.
func contractValidStop() domain.RouteStop {
	moment := time.Now().Add(24 * time.Hour)

	return domain.RouteStop{
		PlaceID:              1,
		Position:             1,
		Name:                 "Museum",
		Description:          "Art museum",
		Categories:           []domain.Category{domain.CategoryMuseum},
		Interests:            []domain.Interest{domain.InterestHistory},
		Address:              "Museum st.",
		VisitDurationMinutes: 60,
		Coordinates:          domain.Coordinates{Latitude: 56.1, Longitude: 44.2},
		ArrivalTime:          moment,
		DepartureTime:        moment.Add(time.Hour),
	}
}

// The server validates its own responses with the same buf.validate rules as
// the request (see core_interceptor.Validation). Values that the database and
// the domain accept must therefore not be rejected by that contract.
func TestConvertStopFromDomainToDTO_SatisfiesThePublishedContract(t *testing.T) {
	t.Run("visit duration above the protobuf limit", func(t *testing.T) {
		stop := contractValidStop()
		// visit_duration_minutes is a SMALLINT (> 0) in PostgreSQL and the
		// domain validator accepts the whole non-negative range.
		stop.VisitDurationMinutes = 1440

		require.NoError(t, protovalidate.Validate(convertStopFromDomainToDTO(stop)))
	})

	t.Run("opening at midnight", func(t *testing.T) {
		stop := contractValidStop()
		stop.WorkingHours = []domain.WorkingHours{{
			Date:     time.Now().Add(24 * time.Hour),
			OpensAt:  new(0),
			ClosesAt: new(60),
		}}

		require.NoError(t, protovalidate.Validate(convertStopFromDomainToDTO(stop)))
	})
}

func TestWorkingHoursDomainToDTO_Empty(t *testing.T) {
	assert.Empty(t, workingHoursDomainToDTO(nil))
	assert.NotNil(t, workingHoursDomainToDTO([]domain.WorkingHours{}))
}

func TestWorkingHoursDomainToDTO_PreservesClosedEntries(t *testing.T) {
	date := time.Date(2030, time.May, 11, 0, 0, 0, 0, time.UTC)

	converted := workingHoursDomainToDTO([]domain.WorkingHours{
		{
			Date:     date,
			IsClosed: true,
		},
	})

	require.Len(t, converted, 1)
	require.NotNil(t, converted[0], "a closed day must not be represented by a nil entry")
	assert.True(t, converted[0].GetIsClosed())
	assert.Equal(t, timestamppb.New(date), converted[0].GetDate())
	assert.Nil(t, converted[0].OpensAt)
	assert.Nil(t, converted[0].ClosesAt)
}
