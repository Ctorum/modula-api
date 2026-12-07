package auth

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	minPasswordLen   = 8
	maxPasswordBytes = 72
	maxUserNameLen   = 60
)

type CredentialsInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (in *CredentialsInput) Normalize() {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
}

func (in *CredentialsInput) ValidateRegistration() error {
	if address, err := mail.ParseAddress(in.Email); err != nil || address.Address != in.Email {
		return errors.New("invalid email")
	}
	return validatePassword(in.Password)
}

func validatePassword(password string) error {
	if len(password) < minPasswordLen || len(password) > maxPasswordBytes {
		return errors.New("password must have between 8 and 72 characters")
	}
	return nil
}

type ProfileInput struct {
	Name *string `json:"name"`
}

func (in *ProfileInput) Validate() error {
	if in.Name == nil {
		return errors.New("name is required")
	}
	trimmed := strings.TrimSpace(*in.Name)
	in.Name = &trimmed
	if utf8.RuneCountInString(trimmed) > maxUserNameLen {
		return errors.New("name must have at most 60 characters")
	}
	return nil
}

type PasswordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type UserOut struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthOut struct {
	Token string  `json:"token"`
	User  UserOut `json:"user"`
}

func toUserOut(u User) UserOut {
	return UserOut{ID: u.ID, Email: u.Email, Name: u.Name, Role: u.Role, CreatedAt: u.CreatedAt}
}
