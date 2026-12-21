package domain

import (
	"fmt"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// User is a registered TripMate user.
type User struct {
	BirthDate time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	// DeletedAt is nil until the user is soft-deleted.
	DeletedAt   *time.Time
	Name        string
	Surname     string
	Username    string
	Description string
	Email       string
	PhoneNumber string
	ID          int64
	// Version is the optimistic-lock version, incremented on every update.
	Version int64
}

// Validate checks the user's identity, version, profile fields, and timestamps.
// It returns ErrNilUser for a nil receiver; all sentinel errors match with
// errors.Is.
func (u *User) Validate() error {
	if u == nil {
		return core_errors.ErrNilUser
	}
	if err := validateID(u.ID); err != nil {
		return err
	}
	if err := validateVersion(u.Version); err != nil {
		return err
	}
	if err := validateUserName(u.Name); err != nil {
		return err
	}
	if err := validateUserSurname(u.Surname); err != nil {
		return err
	}
	if err := validateUserUsername(u.Username); err != nil {
		return err
	}
	if err := validateUserBirthDate(u.BirthDate); err != nil {
		return err
	}
	if err := validateUserDescription(u.Description); err != nil {
		return err
	}
	if err := validateUserEmail(u.Email); err != nil {
		return err
	}
	if err := validatePhoneNumber(u.PhoneNumber); err != nil {
		return err
	}
	if err := validateCreatedAt(u.CreatedAt); err != nil {
		return err
	}
	if err := validateUpdatedAt(u.UpdatedAt); err != nil {
		return err
	}
	if err := validateDeletedAt(u.DeletedAt); err != nil {
		return err
	}
	if err := validateUserDatesOrder(u.BirthDate, u.CreatedAt, u.UpdatedAt, u.DeletedAt); err != nil {
		return err
	}

	return nil
}

// ApplyPatch validates patch, merges its set fields into the user, and
// validates the result. The user's Version must equal patch.Version or
// ErrDifferentVersions is returned. The user is modified only on success; on
// error it is left unchanged.
func (u *User) ApplyPatch(patch *UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	tmp := *u

	if tmp.Version != patch.Version {
		return core_errors.ErrDifferentVersions
	}

	if patch.Name.Set {
		tmp.Name = *patch.Name.Value
	}
	if patch.Surname.Set {
		tmp.Surname = *patch.Surname.Value
	}
	if patch.Username.Set {
		tmp.Username = *patch.Username.Value
	}
	if patch.BirthDate.Set {
		tmp.BirthDate = *patch.BirthDate.Value
	}
	if patch.Description.Set {
		tmp.Description = *patch.Description.Value
	}
	if patch.Email.Set {
		tmp.Email = *patch.Email.Value
	}
	if patch.PhoneNumber.Set {
		tmp.PhoneNumber = *patch.PhoneNumber.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp

	return nil
}

// NewUser builds a User from persisted fields, including its identity, version,
// and timestamps.
func NewUser(
	id int64,
	version int64,
	name string,
	surname string,
	username string,
	birthDate time.Time,
	description string,
	email string,
	phoneNumber string,
	createdAt time.Time,
	updatedAt time.Time,
	deletedAt *time.Time,
) *User {
	return &User{
		ID:          id,
		Version:     version,
		Name:        name,
		Surname:     surname,
		Username:    username,
		BirthDate:   birthDate,
		Description: description,
		Email:       email,
		PhoneNumber: phoneNumber,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		DeletedAt:   deletedAt,
	}
}
