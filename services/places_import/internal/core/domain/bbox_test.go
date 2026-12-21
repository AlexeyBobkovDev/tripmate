package domain

import (
	"testing"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

func TestValidateBBox(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		bbox    string
		wantErr bool
	}{
		{name: "valid", bbox: "56.1,43.7,56.4,44.2"},
		{name: "spaces around parts", bbox: " 56.1 , 43.7 , 56.4 , 44.2 "},
		{name: "three parts", bbox: "56.1,43.7,56.4", wantErr: true},
		{name: "not a number", bbox: "south,west,north,east", wantErr: true},
		{name: "NaN", bbox: "56.1,NaN,56.4,44.2", wantErr: true},
		{name: "infinity", bbox: "56.1,43.7,56.4,+Inf", wantErr: true},
		{name: "inverted latitudes", bbox: "56.4,43.7,56.1,44.2", wantErr: true},
		{name: "inverted longitudes", bbox: "56.1,44.2,56.4,43.7", wantErr: true},
		{name: "latitude out of range", bbox: "-91,43.7,56.4,44.2", wantErr: true},
		{name: "longitude out of range", bbox: "56.1,43.7,56.4,181", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateBBox(tt.bbox)
			if tt.wantErr {
				require.ErrorIs(t, err, core_errors.ErrInvalidBBox)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestParseBBox(t *testing.T) {
	t.Parallel()

	parsed, err := ParseBBox(" 56.1 , 43.7 , 56.4 , 44.2 ")
	require.NoError(t, err)
	require.Equal(t, BBox{South: 56.1, West: 43.7, North: 56.4, East: 44.2}, parsed)

	_, err = ParseBBox("56.1,43.7,56.4")
	require.ErrorIs(t, err, core_errors.ErrInvalidBBox)
}

func TestBBox_Contains(t *testing.T) {
	t.Parallel()

	box := BBox{South: 56.0, West: 43.0, North: 57.0, East: 45.0}
	require.True(t, box.Contains(56.5, 44.0))
	require.True(t, box.Contains(56.0, 43.0), "the border belongs to the box")
	require.False(t, box.Contains(55.9, 44.0))
	require.False(t, box.Contains(56.5, 45.1))
}
