package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// UserPatch carries optional user updates; only fields with Set true are
// applied.
type UserPatch struct {
	Name        Nullable[string]
	Surname     Nullable[string]
	Username    Nullable[string]
	BirthDate   Nullable[time.Time]
	Description Nullable[string]
	Email       Nullable[string]
	PhoneNumber Nullable[string]

	Version int64
}

// Validate checks the version and every set field. It returns ErrNilUserPatch
// for a nil receiver; all sentinel errors match with errors.Is.
func (u *UserPatch) Validate() error {
	if u == nil {
		return core_errors.ErrNilUserPatch
	}
	if err := validateVersion(u.Version); err != nil {
		return err
	}
	if err := validateNullable(u.Name, validateUserName); err != nil {
		return err
	}
	if err := validateNullable(u.Surname, validateUserSurname); err != nil {
		return err
	}
	if err := validateNullable(u.Username, validateUserUsername); err != nil {
		return err
	}
	if err := validateNullable(u.BirthDate, validateUserBirthDate); err != nil {
		return err
	}
	if err := validateNullable(u.Description, validateUserDescription); err != nil {
		return err
	}
	if err := validateNullable(u.Email, validateUserEmail); err != nil {
		return err
	}
	if err := validateNullable(u.PhoneNumber, validatePhoneNumber); err != nil {
		return err
	}

	return nil
}

// NewUserPatch builds a UserPatch from the version it targets plus the optional
// field updates.
func NewUserPatch(
	version int64,
	name Nullable[string],
	surname Nullable[string],
	username Nullable[string],
	birthDate Nullable[time.Time],
	description Nullable[string],
	email Nullable[string],
	phoneNumber Nullable[string],
) *UserPatch {
	return &UserPatch{
		Version:     version,
		Name:        name,
		Surname:     surname,
		Username:    username,
		BirthDate:   birthDate,
		Description: description,
		Email:       email,
		PhoneNumber: phoneNumber,
	}
}
