package auth

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const tokenTTL = 30 * 24 * time.Hour

const minSecretLen = 32

var jwtSecret []byte

func MustInitJWT() {
	s := os.Getenv("JWT_SECRET")
	if len(s) < minSecretLen {
		log.Fatalf("JWT_SECRET must have at least %d characters (e.g. openssl rand -hex 32)", minSecretLen)
	}
	jwtSecret = []byte(s)
}

type Claims struct {
	jwt.RegisteredClaims
	Version int `json:"ver,omitempty"`
}

func GenerateToken(userID string, version int) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
		},
		Version: version,
	})
	return token.SignedString(jwtSecret)
}

func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	}, jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}
	return claims, nil
}
