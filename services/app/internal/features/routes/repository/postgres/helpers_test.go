package routes_postgres_repository

import (
	"time"

	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// fillRouteScan returns a gomock DoAndReturn callback that fills the 7 route
// columns selected by the route queries.
func fillRouteScan(route *domain.Route) func(dest ...any) error {
	return func(dest ...any) error {
		*dest[0].(*int64) = route.ID
		*dest[1].(*int64) = route.TripID
		*dest[2].(*int64) = route.TripVersion
		*dest[3].(*int64) = route.Version
		*dest[4].(*domain.RouteStatus) = route.Status
		*dest[5].(*time.Time) = route.CreatedAt
		*dest[6].(*time.Time) = route.UpdatedAt

		return nil
	}
}

// anyArgs returns n gomock.Any() matchers. It keeps variadic mock expectations
// readable when the exact arguments are not the subject of the test.
func anyArgs(n int) []any {
	matchers := make([]any, n)
	for i := range matchers {
		matchers[i] = gomock.Any()
	}
	return matchers
}
