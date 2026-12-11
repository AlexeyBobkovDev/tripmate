package domain

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

func TestValidateID(t *testing.T) {
	tests := []struct {
		want error
		name string
		id   int64
	}{
		{name: "minimum invalid", id: 0, want: core_errors.ErrInvalidID},
		{name: "negative", id: -1, want: core_errors.ErrInvalidID},
		{name: "minimum integer", id: math.MinInt64, want: core_errors.ErrInvalidID},
		{name: "one", id: 1},
		{name: "positive", id: 42},
		{name: "maximum integer", id: math.MaxInt64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateID(tt.id)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateVersion(t *testing.T) {
	tests := []struct {
		want    error
		name    string
		version int64
	}{
		{name: "zero", version: 0, want: core_errors.ErrInvalidVersion},
		{name: "negative", version: -1, want: core_errors.ErrInvalidVersion},
		{name: "minimum integer", version: math.MinInt, want: core_errors.ErrInvalidVersion},
		{name: "one", version: 1},
		{name: "positive", version: 42},
		{name: "maximum integer", version: math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateVersion(tt.version)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateSystemTimestamps(t *testing.T) {
	tests := []struct {
		validate func(time.Time) error
		wantErr  error
		name     string
	}{
		{name: "created at", validate: validateCreatedAt, wantErr: core_errors.ErrInvalidCreatedAt},
		{name: "updated at", validate: validateUpdatedAt, wantErr: core_errors.ErrInvalidUpdatedAt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			ancientTime := time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)

			require.NoError(t, tt.validate(ancientTime))
			require.NoError(t, tt.validate(now.Add(-time.Second)))
			require.NoError(t, tt.validate(now))
			require.ErrorIs(t, tt.validate(now.Add(time.Second)), tt.wantErr)
			require.ErrorIs(t, tt.validate(time.Time{}), tt.wantErr)
		})
	}
}

func TestValidateDeletedAt(t *testing.T) {
	now := time.Now()
	ancientTime := time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, validateDeletedAt(nil))
	require.NoError(t, validateDeletedAt(&ancientTime))
	require.NoError(t, validateDeletedAt(new(now.Add(-time.Second))))
	require.NoError(t, validateDeletedAt(new(now)))
	require.ErrorIs(t, validateDeletedAt(new(now.Add(time.Second))), core_errors.ErrInvalidDeletedAt)
	require.NoError(t, validateDeletedAt(new(time.Time{})))
}

func TestValidateSystemDatesOrder(t *testing.T) {
	now := time.Now()
	tests := []struct {
		created time.Time
		updated time.Time
		want    error
		deleted *time.Time
		name    string
	}{
		{name: "strict chronological order", created: now, updated: now.Add(time.Hour)},
		{name: "created equals updated", created: now, updated: now},
		{name: "deleted later than updated", created: now, updated: now.Add(time.Hour), deleted: new(now.Add(2 * time.Hour))},
		{name: "deleted equals updated", created: now, updated: now.Add(time.Hour), deleted: new(now.Add(time.Hour))},
		{name: "created after updated", created: now, updated: now.Add(-time.Second), want: core_errors.ErrInvalidUpdatedAt},
		{name: "updated after deleted", created: now, updated: now.Add(time.Hour), deleted: new(now.Add(time.Minute)), want: core_errors.ErrInvalidDeletedAt},
		{name: "no deleted timestamp", created: now, updated: now, deleted: nil},
		{name: "created and updated in same second", created: now, updated: now},
		{name: "deleted much later than updated", created: now, updated: now.Add(time.Hour), deleted: new(now.Add(24 * time.Hour))},
		{name: "all timestamps equal", created: now, updated: now, deleted: new(now)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSystemDatesOrder(tt.created, tt.updated, tt.deleted)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
