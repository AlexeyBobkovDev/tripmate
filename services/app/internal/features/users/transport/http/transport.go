package users_transport_http

import (
	"context"
	"net/http"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_server "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/server"
)

// UsersService is the user operations exposed by the HTTP transport.
//
//go:generate mockgen -source=transport.go -destination=mocks/user_service.go -package mocks
type UsersService interface {
	CreateUser(
		ctx context.Context,
		user *domain.UserCreate,
		password string,
	) (*domain.User, error)
	GetUser(
		ctx context.Context,
		userID int64,
	) (*domain.User, error)
	DeleteUser(
		ctx context.Context,
		userID int64,
	) error
	PatchUser(
		ctx context.Context,
		userID int64,
		userPatch *domain.UserPatch,
	) (*domain.User, error)
}

// UsersHTTPHandler serves the user endpoints.
type UsersHTTPHandler struct {
	usersService UsersService
}

// NewUsersHTTPHandler returns a handler delegating to usersService.
func NewUsersHTTPHandler(
	usersService UsersService,
) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}

// Routes returns the HTTP routes served by the handler.
func (h *UsersHTTPHandler) Routes() []*core_server.Route {
	return []*core_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/{" + UserIDParam + "}",
			Handler: h.GetUser,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/{" + UserIDParam + "}",
			Handler: h.DeleteUser,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/{" + UserIDParam + "}",
			Handler: h.PatchUser,
		},
	}
}
