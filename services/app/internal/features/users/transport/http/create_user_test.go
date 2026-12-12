package users_transport_http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/users/transport/http/mocks"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

func TestUsersTransportHTTP_CreateUser_Success(t *testing.T) {
	userCreate := testutils.UserCreateTest()
	userResponse := testUserResponse()

	ctrl := gomock.NewController(t)
	mockUsersService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockUsersService)

	mockUsersService.
		EXPECT().
		CreateUser(
			gomock.Any(),
			&userCreate,
			testutils.TestPassword,
		).
		Return(&userResponse, nil)

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		testRequestBodyWithDefaults(),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var user UserResponse
	if err := json.NewDecoder(rec.Body).Decode(&user); err != nil {
		require.NoError(t, err)
	}

	assert.Equal(t, testExpectedUserResponse(), user)
}

// The domain explicitly accepts Unicode letters in names, and the database
// stores them, so the transport must not reject a Cyrillic name with the
// ASCII-only "alpha" tag.
func TestUsersTransportHTTP_CreateUser_AcceptsUnicodeName(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUsersService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockUsersService)

	userResponse := testUserResponse()
	mockUsersService.
		EXPECT().
		CreateUser(gomock.Any(), gomock.Any(), "StrongPass1!").
		Return(&userResponse, nil)

	body := `{
		"name": "Алексей",
		"surname": "Бобков",
		"username": "alexey",
		"birth_date": "1990-01-01",
		"description": "Описание",
		"email": "alexey@example.com",
		"phone_number": "+79998887766",
		"password": "StrongPass1!"
	}`

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		strings.NewReader(body),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestUsersTransportHTTP_CreateUser_ServiceError(t *testing.T) {
	serviceError := core_postgres_pool_errors.ErrViolatedForeignKey
	userCreate := testutils.UserCreateTest()

	ctrl := gomock.NewController(t)
	mockUsersService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockUsersService)

	mockUsersService.
		EXPECT().
		CreateUser(
			gomock.Any(),
			&userCreate,
			testutils.TestPassword,
		).
		Return(nil, serviceError)

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		testRequestBodyWithDefaults(),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)

	var returnedServiceError core_http_response.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&returnedServiceError); err != nil {
		require.NoError(t, err)
	}

	assert.Equal(t, "failed to create user", returnedServiceError.Message)
	assert.Equal(t, core_postgres_pool_errors.ErrViolatedForeignKey.Error(), returnedServiceError.Error)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestUsersTransportHTTP_CreateUser_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUsersService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockUsersService)

	mockUsersService.
		EXPECT().
		CreateUser(gomock.Any(), gomock.Any(), gomock.Any()).
		Times(0)

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		testRequestInvalidJSON(),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestUsersTransportHTTP_CreateUser_ValidationError(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "empty name",
			body: `{
				"name": "",
				"surname": "Bobkov",
				"username": "alex",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "+79998887766",
				"password": "robust-password-Ab!(*&^1324"
			}`,
		},
		{
			name: "empty surname",
			body: `{
				"name": "Alex",
				"surname": "",
				"username": "alex",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "+79998887766",
				"password": "robust-password-Ab!(*&^1324"
			}`,
		},
		{
			name: "empty username",
			body: `{
				"name": "Alex",
				"surname": "Bobkov",
				"username": "",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "+79998887766",
				"password": "robust-password-Ab!(*&^1324"
			}`,
		},
		{
			name: "invalid email",
			body: `{
				"name": "Alex",
				"surname": "Bobkov",
				"username": "alex",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex",
				"phone_number": "+79998887766",
				"password": "robust-password-Ab!(*&^1324"
			}`,
		},
		{
			name: "invalid phone",
			body: `{
				"name": "Alex",
				"surname": "Bobkov",
				"username": "alex",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "123",
				"password": "robust-password-Ab!(*&^1324"
			}`,
		},
		{
			name: "invalid birth date format",
			body: `{
				"name": "Alex",
				"surname": "Bobkov",
				"username": "alex",
				"birth_date": "09-06-2010",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "+79998887766",
				"password": "robust-password-Ab!(*&^1324"
			}`,
		},
		{
			name: "password too short",
			body: `{
				"name": "Alex",
				"surname": "Bobkov",
				"username": "alex",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "+79998887766",
				"password": "123"
			}`,
		},
		{
			name: "empty password",
			body: `{
				"name": "Alex",
				"surname": "Bobkov",
				"username": "alex",
				"birth_date": "2010-06-09",
				"description": "description",
				"email": "alex@gmail.com",
				"phone_number": "+79998887766",
				"password": ""
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockUsersService := mocks.NewMockUsersService(ctrl)
			usersTransport := NewUsersHTTPHandler(mockUsersService)

			mockUsersService.
				EXPECT().
				CreateUser(gomock.Any(), gomock.Any(), gomock.Any()).
				Times(0)

			rec, req := testutils.SetupHTTP(
				t,
				http.MethodPost,
				"/api/v1/users",
				strings.NewReader(tt.body),
			)

			req = withTestLogger(t, req)

			usersTransport.CreateUser(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		})
	}
}

func TestUsersTransportHTTP_CreateUser_InvalidBirthdateFormat(t *testing.T) {
	userCreate := testutils.UserCreateTest()
	// Use a valid date format that will fail during parsing
	userCreate.BirthDate = time.Date(2010, 6, 9, 0, 0, 0, 0, time.UTC)

	body, err := json.Marshal(userCreate)
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	mockUsersService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockUsersService)

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		strings.NewReader(string(body)),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestUsersTransportHTTP_CreateUser_TransactionCommitError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockService)

	commitError := errors.New("commit error")

	mockService.EXPECT().
		CreateUser(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, commitError)

	type createUserRequest struct {
		Name        string `json:"name"`
		Surname     string `json:"surname"`
		Username    string `json:"username"`
		Description string `json:"description"`
		BirthDate   string `json:"birth_date"`
		Email       string `json:"email"`
		PhoneNumber string `json:"phone_number"`
		Password    string `json:"password"`
	}

	request := createUserRequest{
		Name:        "John",
		Surname:     "Doe",
		Username:    "johndoe",
		Description: "A test user",
		BirthDate:   "1990-01-01",
		Email:       "john@example.com",
		PhoneNumber: "+1234567890",
		Password:    "password123",
	}
	body, err := json.Marshal(request)
	require.NoError(t, err)

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		strings.NewReader(string(body)),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestUsersTransportHTTP_CreateUser_ParseError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockService := mocks.NewMockUsersService(ctrl)
	usersTransport := NewUsersHTTPHandler(mockService)

	body := `{
		"name": "John",
		"surname": "Doe",
		"username": "johndoe",
		"email": "john@example.com",
		"password": "password123",
		"birthdate": "invalid-date",
		"phone_number": "+1234567890",
		"description": "A test user"
	}`

	rec, req := testutils.SetupHTTP(
		t,
		http.MethodPost,
		"/api/v1/users",
		strings.NewReader(body),
	)

	req = withTestLogger(t, req)

	usersTransport.CreateUser(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}
