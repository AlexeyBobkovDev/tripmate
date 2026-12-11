package domain

import (
	"testing"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type validatable interface {
	Validate() error
}

func TestNilReceiversReturnTypedErrors(t *testing.T) {
	tests := []struct {
		value validatable
		want  error
		name  string
	}{
		{name: "meal requirement", value: (*MealRequirement)(nil), want: core_errors.ErrNilMealRequirement},
		{name: "route", value: (*Route)(nil), want: core_errors.ErrNilRoute},
		{name: "route create", value: (*RouteCreate)(nil), want: core_errors.ErrNilRouteCreate},
		{name: "route day", value: (*RouteDay)(nil), want: core_errors.ErrNilRouteDay},
		{name: "route stop", value: (*RouteStop)(nil), want: core_errors.ErrNilRouteStop},
		{name: "trip", value: (*Trip)(nil), want: core_errors.ErrNilTrip},
		{name: "trip create", value: (*TripCreate)(nil), want: core_errors.ErrNilTripCreate},
		{name: "trip patch", value: (*TripPatch)(nil), want: core_errors.ErrNilTripPatch},
		{name: "user", value: (*User)(nil), want: core_errors.ErrNilUser},
		{name: "user create", value: (*UserCreate)(nil), want: core_errors.ErrNilUserCreate},
		{name: "user patch", value: (*UserPatch)(nil), want: core_errors.ErrNilUserPatch},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The interface value is non-nil while the pointer inside is nil -
			// exactly the case a plain `if obj == nil` cannot catch. (Don't use
			// require.NotNil here: testify looks through the interface.)
			if tt.value == nil {
				t.Fatal("test case must be a typed nil, not a nil interface")
			}
			require.ErrorIs(t, tt.value.Validate(), tt.want)
		})
	}
}
