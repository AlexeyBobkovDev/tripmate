package trips_transport_http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/transport/http/mocks"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

func TestTripsTransportHTTP_GetTrip_InvalidIDs(t *testing.T) {
	tests := invalidTripIDCases()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockService := mocks.NewMockTripsService(ctrl)
			handler := NewTripsHTTPHandler(mockService)

			mockService.EXPECT().
				GetTrip(gomock.Any(), gomock.Any(), gomock.Any()).
				Times(0)

			rec, req := testutils.SetupHTTP(t, http.MethodGet, fmt.Sprintf("/trips/%s/%s", tt.ownerID, tt.tripID), nil)

			req.SetPathValue("ownerID", tt.ownerID)
			req.SetPathValue("tripID", tt.tripID)
			req = withTestLogger(t, req)

			handler.GetTrip(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}

func TestTripsTransportHTTP_GetTrip_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockService := mocks.NewMockTripsService(ctrl)
	handler := NewTripsHTTPHandler(mockService)

	expectedTrip := testTripResponse()

	mockService.EXPECT().
		GetTrip(gomock.Any(), int64(1), int64(1)).
		Return(&expectedTrip, nil)

	rec, req := testutils.SetupHTTP(t, http.MethodGet, "/trips/1/1", nil)

	req.SetPathValue("ownerID", "1")
	req.SetPathValue("tripID", "1")
	req = withTestLogger(t, req)

	handler.GetTrip(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var body TripResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))

	assert.Equal(t, testExpectedTripResponse().ID, body.ID)
	assert.Equal(t, testExpectedTripResponse().OwnerID, body.OwnerID)
	assert.Equal(t, testExpectedTripResponse().Name, body.Name)
}

func TestTripsTransportHTTP_GetTrip_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockService := mocks.NewMockTripsService(ctrl)
	handler := NewTripsHTTPHandler(mockService)

	mockService.EXPECT().
		GetTrip(gomock.Any(), int64(1), int64(1)).
		Return(nil, errors.Join(pgx.ErrNoRows, core_errors.ErrNotFound))

	rec, req := testutils.SetupHTTP(t, http.MethodGet, "/trips/1/1", nil)

	req.SetPathValue("ownerID", "1")
	req.SetPathValue("tripID", "1")
	req = withTestLogger(t, req)

	handler.GetTrip(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
