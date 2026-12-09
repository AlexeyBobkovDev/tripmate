package users_service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/users/service/mocks"
)

func TestUsersService_DeleteUser_InvalidID(t *testing.T) {
	tests := []struct {
		name string
		id   int64
	}{
		{
			name: "negative ID",
			id:   -1,
		},
		{
			name: "zero ID",
			id:   0,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				mockPasswordManager := mocks.NewMockPasswordManager(ctrl)
				mockUsersRepository := mocks.NewMockUsersRepository(ctrl)
				usersService := NewUsersService(mockUsersRepository, mockPasswordManager)

				mockUsersRepository.EXPECT().
					DeleteUser(
						gomock.Any(),
						gomock.Any(),
					).
					Times(0)

				err := usersService.DeleteUser(context.Background(), tt.id)

				require.ErrorIs(t, err, core_errors.ErrBadRequest)
			},
		)
	}
}

func TestUsersService_DeleteUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPasswordManager := mocks.NewMockPasswordManager(ctrl)
	mockUsersRepository := mocks.NewMockUsersRepository(ctrl)
	usersService := NewUsersService(mockUsersRepository, mockPasswordManager)

	userID := int64(1)

	mockUsersRepository.
		EXPECT().
		DeleteUser(context.Background(), userID).
		Return(nil)

	err := usersService.DeleteUser(context.Background(), userID)
	require.NoError(t, err)
}

func TestUsersService_DeleteUser_RepositoryError_ErrViolatedForeignKey(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPasswordManager := mocks.NewMockPasswordManager(ctrl)
	mockUsersRepository := mocks.NewMockUsersRepository(ctrl)
	usersService := NewUsersService(mockUsersRepository, mockPasswordManager)

	userID := int64(1)

	mockUsersRepository.
		EXPECT().
		DeleteUser(context.Background(), userID).
		Return(core_postgres_pool_errors.ErrViolatedForeignKey)

	err := usersService.DeleteUser(context.Background(), userID)
	require.ErrorIs(t, err, core_postgres_pool_errors.ErrViolatedForeignKey)
}

func TestUsersService_DeleteUser_RepositoryError_ErrNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockPasswordManager := mocks.NewMockPasswordManager(ctrl)
	mockUsersRepository := mocks.NewMockUsersRepository(ctrl)
	usersService := NewUsersService(mockUsersRepository, mockPasswordManager)

	userID := int64(1)

	mockUsersRepository.
		EXPECT().
		DeleteUser(context.Background(), userID).
		Return(core_errors.ErrNotFound)

	err := usersService.DeleteUser(context.Background(), userID)
	require.ErrorIs(t, err, core_errors.ErrNotFound)
}
