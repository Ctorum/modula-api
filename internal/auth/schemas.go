package auth

import (
	"errors"
	"net/mail"
	"strings"
)

const (
	minPasswordLen   = 8
	maxPasswordBytes = 72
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
	if len(in.Password) < minPasswordLen || len(in.Password) > maxPasswordBytes {
		return errors.New("password must have between 8 and 72 characters")
	}
	return nil
}

type UserOut struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type AuthOut struct {
	Token string  `json:"token"`
	User  UserOut `json:"user"`
}

func toUserOut(u User) UserOut {
	return UserOut{ID: u.ID, Email: u.Email, Role: u.Role}
}
