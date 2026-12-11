package core_utils_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	core_utils "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/utils"
)

type paramCase struct {
	name     string
	expected string
}

// commonParamCases is the shared lookup table for the path and query parameter
// getters: both only read the value stored under the requested key.
func commonParamCases() []paramCase {
	return []paramCase{
		{name: "name", expected: "Alexey"},
		{name: "age", expected: "15"},
		{name: "city", expected: "Dunkirk"},
		{name: "empty", expected: ""},
		{name: "missing", expected: ""},
		{name: "special-chars", expected: "user-123"},
		{name: "unicode", expected: "测试"},
		{name: "numbers", expected: "12345"},
		{name: "mixed-chars", expected: "user_name123"},
	}
}

// newTestRequest builds the empty GET request used by the parameter getter
// tests and benchmarks.
func newTestRequest(tb testing.TB) *http.Request {
	tb.Helper()

	r, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"http://example.com",
		nil,
	)
	if err != nil {
		tb.Fatalf("failed to create new request: %v", err)
	}

	return r
}

func TestGetPathParam(t *testing.T) {
	for _, param := range commonParamCases() {
		r := newRequestWithPathParam(t, param.name, param.expected)
		value := core_utils.GetPathParam(r, param.name)
		if value != param.expected {
			t.Errorf("expected(%s) != value(%s)", param.expected, value)
		}
	}
}

func TestGetPathParam_NonexistentParam(t *testing.T) {
	r := newRequestWithPathParam(t, "existing", "value")

	// Test getting a parameter that doesn't exist
	value := core_utils.GetPathParam(r, "nonexistent")
	assert.Empty(t, value, "Expected empty string for nonexistent parameter")
}

func TestGetPathParam_EmptyRequest(t *testing.T) {
	// Test with nil request
	var r *http.Request = nil
	assert.Panics(t, func() {
		core_utils.GetPathParam(r, "any")
	}, "Expected panic for nil request")
}

func TestGetPathParam_WithMultipleParams(t *testing.T) {
	r := newTestRequest(t)

	// Set multiple path parameters
	r.SetPathValue("id", "123")
	r.SetPathValue("name", "test")
	r.SetPathValue("category", "general")

	// Test getting each parameter
	assert.Equal(t, "123", core_utils.GetPathParam(r, "id"))
	assert.Equal(t, "test", core_utils.GetPathParam(r, "name"))
	assert.Equal(t, "general", core_utils.GetPathParam(r, "category"))
	assert.Empty(t, core_utils.GetPathParam(r, "nonexistent"))
}

func newRequestWithPathParam(tb testing.TB, name, value string) *http.Request {
	tb.Helper()
	r := newTestRequest(tb)

	r.SetPathValue(name, value)

	return r
}

func BenchmarkGetPathParam_OneParam(b *testing.B) {
	r := newTestRequest(b)
	r.SetPathValue("a", "1")

	b.ResetTimer()

	for b.Loop() {
		core_utils.GetPathParam(r, "name")
	}
}

func BenchmarkGetPathParam_ManyParams(b *testing.B) {
	r := newTestRequest(b)
	r.SetPathValue("a", "1")
	r.SetPathValue("b", "2")
	r.SetPathValue("c", "3")
	r.SetPathValue("d", "4")

	b.ResetTimer()

	for b.Loop() {
		core_utils.GetPathParam(r, "name")
	}
}
