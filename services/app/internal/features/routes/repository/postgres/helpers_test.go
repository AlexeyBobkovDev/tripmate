package routes_postgres_repository

import "go.uber.org/mock/gomock"

// anyArgs returns n gomock.Any() matchers. It keeps variadic mock expectations
// readable when the exact arguments are not the subject of the test.
func anyArgs(n int) []any {
	matchers := make([]any, n)
	for i := range matchers {
		matchers[i] = gomock.Any()
	}
	return matchers
}
