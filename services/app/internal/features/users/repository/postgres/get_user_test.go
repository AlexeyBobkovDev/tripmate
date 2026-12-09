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

	pool_mocks "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/mocks"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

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
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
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
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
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

func TestUsersRepository_GetUser_Deleted(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Mock the OpTimeout method
	mockPool.
		EXPECT().
		OpTimeout().
		Return(15 * time.Second)

	// Mock the Scan method to return no rows (because deleted_at is not NULL)
	mockRow.EXPECT().
		Scan(
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(pgx.ErrNoRows)

	// Mock the QueryRow method to return no rows (because deleted_at is not NULL)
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

func TestUsersRepository_GetUser_DatabaseError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Mock the OpTimeout method
	mockPool.
		EXPECT().
		OpTimeout().
		Return(15 * time.Second)

	// Mock the Scan method to return a database error
	mockRow.EXPECT().
		Scan(
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(errors.New("database error"))

	// Mock the QueryRow method to return a database error
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.Error(t, err)
	assert.Nil(t, retrievedUser)

	// Check that the error is wrapped correctly
	require.ErrorContains(t, err, "get user")
}

func TestUsersRepository_GetUser_SpecificDatabaseError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Mock the OpTimeout method
	mockPool.
		EXPECT().
		OpTimeout().
		Return(15 * time.Second)

	// Mock the Scan method to return a specific database error
	dbError := errors.New("connection timeout")
	mockRow.EXPECT().
		Scan(
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(dbError)

	// Mock the QueryRow method to return a specific database error
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.Error(t, err)
	assert.Nil(t, retrievedUser)

	// Check that the error is wrapped correctly
	require.ErrorContains(t, err, "get user")
	require.ErrorContains(t, err, "connection timeout")
}

func TestUsersRepository_GetUser_ContextTimeout(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Mock the OpTimeout method to return a very short timeout
	mockPool.
		EXPECT().
		OpTimeout().
		Return(1 * time.Nanosecond)

	// Mock the Scan method to simulate a timeout
	mockRow.EXPECT().
		Scan(
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(context.DeadlineExceeded)

	// Mock the QueryRow method to simulate a timeout
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.Error(t, err)
	assert.Nil(t, retrievedUser)

	// Check that the error is wrapped correctly
	require.ErrorContains(t, err, "get user")
	require.ErrorContains(t, err, "deadline exceeded")
}

func TestUsersRepository_Get_TransactionCommitError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Mock the OpTimeout method to return a very short timeout
	mockPool.
		EXPECT().
		OpTimeout().
		Return(1 * time.Nanosecond)

	// Mock the Scan method to simulate a timeout
	mockRow.EXPECT().
		Scan(
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(context.DeadlineExceeded)

	// Mock the QueryRow method to simulate a timeout
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.Error(t, err)
	assert.Nil(t, retrievedUser)

	// Check that the error is wrapped correctly
	require.ErrorContains(t, err, "get user")
	require.ErrorContains(t, err, "deadline exceeded")
}

func TestUsersRepository_GetUser_ErrorHandling(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPool := pool_mocks.NewMockPool(ctrl)
	mockRow := pool_mocks.NewMockRow(ctrl)
	repo := NewUsersRepository(mockPool)

	ctx := context.Background()
	userID := int64(1)

	// Mock the OpTimeout method
	mockPool.
		EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	// Mock the Scan method to return a specific error
	mockRow.EXPECT().
		Scan(
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(errors.New("database error"))

	// Mock the database to return a specific error
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getUserQuery, userID).
		Return(mockRow)

	retrievedUser, err := repo.GetUser(ctx, userID)
	require.Error(t, err)
	assert.Nil(t, retrievedUser)

	// Check that the error is wrapped correctly
	require.ErrorContains(t, err, "get user")
	require.ErrorContains(t, err, "database error")
}
