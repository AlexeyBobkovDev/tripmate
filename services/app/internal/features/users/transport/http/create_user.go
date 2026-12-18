package users_transport_http

import (
	"net/http"
	"time"

	core_consts "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/consts"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_http_request "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/request"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
)

// CreateUserRequest is the JSON body for registering a user.
type CreateUserRequest struct {
	Name        string `json:"name"           validate:"required,min=1,max=50,alphaunicode"          example:"Name"`
	Surname     string `json:"surname"        validate:"required,min=1,max=50,alphaunicode"          example:"Surname"`
	Username    string `json:"username"       validate:"required,min=1,max=100"                      example:"Username"`
	Description string `json:"description"    validate:"max=1000"                                    example:"Some kind of description"`
	BirthDate   string `json:"birth_date"     validate:"required,datetime=2006-01-02"                example:"2006-01-02"`
	Email       string `json:"email"          validate:"required,email"                              example:"checkemail@gmail.com"`
	PhoneNumber string `json:"phone_number"   validate:"required,e164"                               example:"+79990746978"`
	Password    string `json:"password"       validate:"required,min=8,max=100"                      example:"some-random-ROBUST-password-1234!!!"`
}

// Validate checks that BirthDate uses the 2006-01-02 layout. It returns
// ErrNilCreateUserRequest for a nil receiver or ErrInvalidBirthDateFormat.
func (request *CreateUserRequest) Validate() error {
	if request == nil {
		return core_errors.ErrNilCreateUserRequest
	}
	if _, err := time.Parse(core_consts.Layout, request.BirthDate); err != nil {
		return core_errors.ErrInvalidBirthDateFormat
	}

	return nil
}

// CreateUser handles POST /users. It responds 201 with the created user, or an
// error status (400, 409, or 500) with an ErrorResponse body.
//
// CreateUser godoc
//
//	@Summary		Create User
//	@Description	Creates a new user
//	@ID				create-user
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateUserRequest					true	"User data"
//	@Success		201		{object}	UserResponse						"Created user"
//	@Failure		400		{object}	core_http_response.ErrorResponse	"Invalid user data"
//	@Failure		409		{object}	core_http_response.ErrorResponse	"Conflict"
//	@Failure		500		{object}	core_http_response.ErrorResponse	"Internal Server Error"
//	@Router			/users [post]
func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(rw, logger)

	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed decode request",
		)
		return
	}

	userDomain, userPassword, err := createUserDomainFromDTO(request)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to parse birthdate",
		)
		return
	}

	response, err := h.usersService.CreateUser(ctx, userDomain, userPassword)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to create user",
		)
		return
	}

	userResponse := userDTOFromDomain(response)
	responseHandler.JSONResponse(
		http.StatusCreated,
		userResponse,
	)
}

// createUserDomainFromDTO converts the request into a domain.UserCreate and
// returns the raw password separately. It returns ErrInvalidUserBirthdate when
// the birth date cannot be parsed.
func createUserDomainFromDTO(dto CreateUserRequest) (*domain.UserCreate, string, error) {
	birthDate, err := time.Parse(core_consts.Layout, dto.BirthDate)
	if err != nil {
		return nil, "", core_errors.ErrInvalidUserBirthdate
	}
	return domain.NewUserCreate(
		dto.Name,
		dto.Surname,
		dto.Username,
		birthDate,
		dto.Description,
		dto.Email,
		dto.PhoneNumber,
	), dto.Password, nil
}
