package trips_transport_http

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/transport/http/mocks"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

func TestTripsTransportHTTP_DeleteTrip_InvalidIDs(t *testing.T) {
	tests := invalidTripIDCases()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockService := mocks.NewMockTripsService(ctrl)
			handler := NewTripsHTTPHandler(mockService)

			mockService.EXPECT().
				DeleteTrip(gomock.Any(), gomock.Any(), gomock.Any()).
				Times(0)

			rec, req := testutils.SetupHTTP(t, http.MethodDelete, fmt.Sprintf("/trips/%s/%s", tt.ownerID, tt.tripID), nil)

			req.SetPathValue("ownerID", tt.ownerID)
			req.SetPathValue("tripID", tt.tripID)
			req = withTestLogger(t, req)

			handler.DeleteTrip(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}

func TestTripsTransportHTTP_DeleteTrip_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockService := mocks.NewMockTripsService(ctrl)
	handler := NewTripsHTTPHandler(mockService)

	mockService.EXPECT().
		DeleteTrip(gomock.Any(), int64(1), int64(1)).
		Return(nil)

	rec, req := testutils.SetupHTTP(t, http.MethodDelete, "/trips/1/1", nil)

	req.SetPathValue("ownerID", "1")
	req.SetPathValue("tripID", "1")
	req = withTestLogger(t, req)

	handler.DeleteTrip(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
}

func TestTripsTransportHTTP_DeleteTrip_ServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockService := mocks.NewMockTripsService(ctrl)
	handler := NewTripsHTTPHandler(mockService)

	mockService.EXPECT().
		DeleteTrip(gomock.Any(), int64(1), int64(1)).
		Return(errors.New("service error"))

	rec, req := testutils.SetupHTTP(t, http.MethodDelete, "/trips/1/1", nil)

	req.SetPathValue("ownerID", "1")
	req.SetPathValue("tripID", "1")
	req = withTestLogger(t, req)

	handler.DeleteTrip(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestTripsTransportHTTP_DeleteTrip_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockService := mocks.NewMockTripsService(ctrl)
	handler := NewTripsHTTPHandler(mockService)

	mockService.EXPECT().
		DeleteTrip(gomock.Any(), int64(1), int64(1)).
		Return(core_errors.ErrNotFound)

	rec, req := testutils.SetupHTTP(t, http.MethodDelete, "/trips/1/1", nil)

	req.SetPathValue("ownerID", "1")
	req.SetPathValue("tripID", "1")
	req = withTestLogger(t, req)

	handler.DeleteTrip(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
