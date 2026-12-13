package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// UserCreate is the input for registering a user.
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

// Validate checks the user's name, surname, username, birth date, description,
// email, and phone number. It returns ErrNilUserCreate for a nil receiver; all
// sentinel errors match with errors.Is.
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

// ValidatePassword checks password strength: at least eight non-space
// characters with a digit, an uppercase letter, a lowercase letter, and a
// punctuation symbol. It returns ErrInvalidUserPassword, which matches with
// errors.Is.
func ValidatePassword(password string) error {
	return validateUserPassword(password)
}

// NewUserCreate builds a UserCreate from the given fields. PasswordHash is left
// empty; the caller must set it after hashing.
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
