package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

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

func (u *UserPatch) Validate() error {
	if u == nil {
		return core_errors.ErrNilUserPatch
	}
	if err := validateVersion(u.Version); err != nil {
		return err
	}
	if u.Name.Set {
		if err := validateUserName(*u.Name.Value); err != nil {
			return err
		}
	}
	if u.Surname.Set {
		if err := validateUserSurname(*u.Surname.Value); err != nil {
			return err
		}
	}
	if u.Username.Set {
		if err := validateUserUsername(*u.Username.Value); err != nil {
			return err
		}
	}
	if u.BirthDate.Set {
		if err := validateUserBirthDate(*u.BirthDate.Value); err != nil {
			return err
		}
	}
	if u.Description.Set {
		if err := validateUserDescription(*u.Description.Value); err != nil {
			return err
		}
	}
	if u.Email.Set {
		if err := validateUserEmail(*u.Email.Value); err != nil {
			return err
		}
	}
	if u.PhoneNumber.Set {
		if err := validatePhoneNumber(*u.PhoneNumber.Value); err != nil {
			return err
		}
	}

	return nil
}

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
