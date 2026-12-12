package users_postgres_repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
	pool_mocks "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/mocks"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

const userScanDestinationsAmount = 12

// userScanArgs returns the gomock.Any() matchers for the user row Scan. It
// keeps variadic mock expectations readable when the exact arguments are not
// the subject of the test.
func userScanArgs() []any {
	matchers := make([]any, userScanDestinationsAmount)
	for i := range matchers {
		matchers[i] = gomock.Any()
	}

	return matchers
}

func TestUsersRepository_GetUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Create a test user
	testUser := testutils.UserTest()

	// Mock the OpTimeout method
	mockPool.
		EXPECT().
		OpTimeout().
		Return(15 * time.Second)

	// Mock the Scan method to fill the row with the test user
	mockRow.EXPECT().
		Scan(
			userScanArgs()...,
		).
		DoAndReturn(func(scanDestination ...any) error {
			*scanDestination[0].(*int64) = testUser.ID
			*scanDestination[1].(*int64) = testUser.Version
			*scanDestination[2].(*string) = testUser.Name
			*scanDestination[3].(*string) = testUser.Surname
			*scanDestination[4].(*string) = testUser.Username
			*scanDestination[5].(*time.Time) = testUser.BirthDate
			*scanDestination[6].(*string) = testUser.Description
			*scanDestination[7].(*string) = testUser.Email
			*scanDestination[8].(*string) = testUser.PhoneNumber
			*scanDestination[9].(*time.Time) = testUser.CreatedAt
			*scanDestination[10].(*time.Time) = testUser.UpdatedAt
			*scanDestination[11].(**time.Time) = testUser.DeletedAt

			return nil
		})

	// Mock the QueryRow method to return the test user
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, retrievedUser)

	assert.Equal(t, testUser.ID, retrievedUser.ID)
	assert.Equal(t, testUser.Name, retrievedUser.Name)
	assert.Equal(t, testUser.Email, retrievedUser.Email)
}

func TestUsersRepository_GetUser_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(999)

	// Mock the OpTimeout method
	mockPool.
		EXPECT().
		OpTimeout().
		Return(15 * time.Second)

	// Mock the Scan method to return no rows
	mockRow.EXPECT().
		Scan(
			userScanArgs()...,
		).
		Return(pgx.ErrNoRows)

	// Mock the QueryRow method to return no rows
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.Error(t, err)
	assert.Nil(t, retrievedUser)

	// Check that the error is wrapped correctly
	require.ErrorContains(t, err, "get user")
	require.ErrorContains(t, err, "no rows in result set")
}

func TestUsersRepository_GetUser_ScanError(t *testing.T) {
	tests := []struct {
		name          string
		scanError     error
		errorContains []string
		errorIs       []error
	}{
		{
			name:          "database error",
			scanError:     errors.New("database error"),
			errorContains: []string{"get user", "database error"},
		},
		{
			name:          "specific database error",
			scanError:     errors.New("connection timeout"),
			errorContains: []string{"get user", "connection timeout"},
		},
		{
			name:          "context timeout",
			scanError:     context.DeadlineExceeded,
			errorContains: []string{"get user", "deadline exceeded"},
		},
		{
			name:          "mapped no rows becomes not found",
			scanError:     core_postgres_pool_errors.ErrNoRows,
			errorContains: []string{"get user"},
			errorIs:       []error{core_errors.ErrNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			mockPool := pool_mocks.NewMockPool(ctrl)
			mockRow := pool_mocks.NewMockRow(ctrl)
			repo := NewUsersRepository(mockPool)

			ctx := context.Background()
			userID := int64(1)

			mockPool.
				EXPECT().
				OpTimeout().
				Return(15 * time.Second)

			mockRow.EXPECT().
				Scan(
					userScanArgs()...,
				).
				Return(tt.scanError)

			mockPool.
				EXPECT().
				QueryRow(gomock.Any(), getUserQuery, userID).
				Return(mockRow)

			retrievedUser, err := repo.GetUser(ctx, userID)
			require.Error(t, err)
			assert.Nil(t, retrievedUser)

			for _, expected := range tt.errorContains {
				require.ErrorContains(t, err, expected)
			}
			for _, expected := range tt.errorIs {
				require.ErrorIs(t, err, expected)
			}
		})
	}
}
