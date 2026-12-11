package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type UserCreate struct {
	Name         string
	Surname      string
	Username     string
	BirthDate    time.Time
	Description  string
	Email        string
	PhoneNumber  string
	PasswordHash string
}

func (u *UserCreate) Validate() error {
	if u == nil {
		return core_errors.ErrNilUserCreate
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

	return nil
}

func ValidatePassword(password string) error {
	return validateUserPassword(password)
}

func NewUserCreate(
	name string,
	surname string,
	username string,
	birthDate time.Time,
	description string,
	email string,
	phoneNumber string,
) *UserCreate {
	return &UserCreate{
		Name:        name,
		Surname:     surname,
		Username:    username,
		BirthDate:   birthDate,
		Description: description,
		Email:       email,
		PhoneNumber: phoneNumber,
	}
}
