package places_service

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// stubGeocoder records calls and returns a fixed result.
type stubGeocoder struct {
	err   error
	city  domain.City
	calls int
}

// Geocode implements Geocoder.
func (g *stubGeocoder) Geocode(context.Context, string) (domain.City, error) {
	g.calls++
	return g.city, g.err
}

func TestResolveCity_Precedence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		wantErr   error
		geocoder  *stubGeocoder
		name      string
		city      string
		bbox      string
		wantName  string
		wantBBox  string
		wantCalls int
	}{
		{
			name:     "explicit bbox wins",
			city:     "Atlantis",
			bbox:     "1,2,3,4",
			geocoder: &stubGeocoder{city: domain.City{Name: "Atlantis", BBox: "5,6,7,8"}},
			wantName: "Atlantis",
			wantBBox: "1,2,3,4",
		},
		{
			name:     "explicit bbox keeps the cleaned input as the name",
			city:     "  New   York ",
			bbox:     "1,2,3,4",
			wantName: "New York",
			wantBBox: "1,2,3,4",
		},
		{
			name:      "every city is geocoded, even the default one",
			city:      "Nizhny Novgorod",
			geocoder:  &stubGeocoder{city: domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"}},
			wantName:  "Nizhny Novgorod",
			wantBBox:  "56.18,43.75,56.42,44.25",
			wantCalls: 1,
		},
		{
			name:      "a city in another language is geocoded too",
			city:      "Тверь",
			geocoder:  &stubGeocoder{city: domain.City{Name: "Tver", BBox: "56.78,35.72,56.94,36.07"}},
			wantName:  "Tver",
			wantBBox:  "56.78,35.72,56.94,36.07",
			wantCalls: 1,
		},
		{
			name:      "unknown city is geocoded",
			city:      "Atlantis",
			geocoder:  &stubGeocoder{city: domain.City{Name: "Atlantis", BBox: "10,20,30,40"}},
			wantName:  "Atlantis",
			wantBBox:  "10,20,30,40",
			wantCalls: 1,
		},
		{
			name:    "unknown city without geocoder",
			city:    "Atlantis",
			wantErr: ErrUnknownCityBBox,
		},
		{
			name:      "geocoder error",
			city:      "Atlantis",
			geocoder:  &stubGeocoder{err: core_errors.ErrGeocodingFailed},
			wantErr:   core_errors.ErrGeocodingFailed,
			wantCalls: 1,
		},
		{
			name:      "geocoder returns invalid bbox",
			city:      "Atlantis",
			geocoder:  &stubGeocoder{city: domain.City{Name: "Atlantis", BBox: "not-a-bbox"}},
			wantErr:   core_errors.ErrGeocodingFailed,
			wantCalls: 1,
		},
		{
			name:      "geocoder returns empty bbox",
			city:      "Atlantis",
			geocoder:  &stubGeocoder{city: domain.City{Name: "Atlantis", BBox: " "}},
			wantErr:   core_errors.ErrGeocodingFailed,
			wantCalls: 1,
		},
		{
			name:      "geocoder returns empty name",
			city:      "Atlantis",
			geocoder:  &stubGeocoder{city: domain.City{BBox: "10,20,30,40"}},
			wantErr:   core_errors.ErrGeocodingFailed,
			wantCalls: 1,
		},
		{
			name:      "geocoder name is normalized",
			city:      "atlantis",
			geocoder:  &stubGeocoder{city: domain.City{Name: "  New   Atlantis ", BBox: "10,20,30,40"}},
			wantName:  "New Atlantis",
			wantBBox:  "10,20,30,40",
			wantCalls: 1,
		},
		{
			name:    "too few coordinates",
			city:    "Nizhny Novgorod",
			bbox:    "1,2,3",
			wantErr: core_errors.ErrInvalidBBox,
		},
		{
			name:    "inverted latitudes",
			city:    "Nizhny Novgorod",
			bbox:    "60,43,56,44",
			wantErr: core_errors.ErrInvalidBBox,
		},
		{
			name:    "empty city with explicit bbox",
			city:    "  ",
			bbox:    "1,2,3,4",
			wantErr: ErrEmptyCityName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var geocoder Geocoder
			if tt.geocoder != nil {
				geocoder = tt.geocoder
			}
			got, err := ResolveCity(context.Background(), tt.city, tt.bbox, geocoder)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantName, got.Name)
				assert.Equal(t, tt.wantBBox, got.BBox)
			}
			if tt.geocoder != nil {
				assert.Equal(t, tt.wantCalls, tt.geocoder.calls)
			}
		})
	}
}

// BenchmarkResolveCity measures both resolution paths: the geocoder round for
// a free-form city and the direct use of an explicit bounding box.
func BenchmarkResolveCity(b *testing.B) {
	geocoder := &stubGeocoder{city: domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"}}
	ctx := context.Background()

	b.Run("geocoder", func(b *testing.B) {
		for b.Loop() {
			if _, err := ResolveCity(ctx, "Nizhny Novgorod", "", geocoder); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("explicit bbox", func(b *testing.B) {
		for b.Loop() {
			if _, err := ResolveCity(ctx, "Nizhny Novgorod", "56.18,43.75,56.42,44.25", nil); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// FuzzResolveCity checks that an accepted city has a normalized non-empty name
// and a valid bounding box, and that an explicit bbox never calls the
// geocoder.
func FuzzResolveCity(f *testing.F) {
	for _, seed := range []struct{ city, bbox string }{
		{"Nizhny Novgorod", ""},
		{"  moscow ", ""},
		{"Tver", "56.78,35.72,56.94,36.07"},
		{"", "1,2,3,4"},
		{"Atlantis", "nan,nan,nan,nan"},
	} {
		f.Add(seed.city, seed.bbox)
	}

	f.Fuzz(func(t *testing.T, city, bbox string) {
		geocoder := &stubGeocoder{city: domain.City{Name: "Fuzzed City", BBox: "10,20,30,40"}}
		resolved, err := ResolveCity(context.Background(), city, bbox, geocoder)
		if err != nil {
			return
		}
		require.NotEmpty(t, resolved.Name)
		assert.Equal(t, strings.Join(strings.Fields(resolved.Name), " "), resolved.Name)
		require.NoError(t, domain.ValidateBBox(resolved.BBox))
		if strings.TrimSpace(bbox) != "" {
			assert.Zero(t, geocoder.calls, "an explicit bbox must not call the geocoder")
		}
	})
}

// FuzzValidateBBox checks that an accepted box has four finite coordinates
// with south < north and west < east.
func FuzzValidateBBox(f *testing.F) {
	for _, bbox := range []string{
		"56.18,43.75,56.42,44.25",
		"-90,-180,90,180",
		"0,0,0.1,0.1",
		"1,2,3",
		"60,43,56,44",
		"nan,nan,nan,nan",
		"inf,0,1,1",
	} {
		f.Add(bbox)
	}

	f.Fuzz(func(t *testing.T, bbox string) {
		if domain.ValidateBBox(bbox) != nil {
			return
		}
		parts := strings.Split(bbox, ",")
		require.Len(t, parts, 4)
		values := make([]float64, 0, 4)
		for _, part := range parts {
			value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			require.NoError(t, err)
			require.False(t, math.IsNaN(value) || math.IsInf(value, 0))
			values = append(values, value)
		}
		assert.Less(t, values[0], values[2])
		assert.Less(t, values[1], values[3])
	})
}
