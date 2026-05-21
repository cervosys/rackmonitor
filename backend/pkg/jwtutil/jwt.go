package jwtutil

import (
	"errors"
	"fmt"
	"os"
	"time"

	"racktempmonitor/internal/model"

	"github.com/golang-jwt/jwt/v5"
)

// contextKey is an unexported type to avoid collisions in context values.
type contextKey string

const ContextClaimsKey contextKey = "jwtClaims"

// tokenTTL is the JWT lifetime. Override via JWT_TTL_HOURS env var.
const defaultTTLHours = 24

type claims struct {
	model.JWTClaims
	jwt.RegisteredClaims
}

// secret returns the signing secret from the environment.
// Panics at startup if JWT_SECRET is not set (fail-fast).
func secret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		panic("jwtutil: JWT_SECRET environment variable is not set")
	}
	return []byte(s)
}

// Sign creates a signed JWT for the given user.
func Sign(userID, username string, role model.UserRole) (string, error) {
	ttl := time.Duration(defaultTTLHours) * time.Hour

	c := claims{
		JWTClaims: model.JWTClaims{
			UserID:   userID,
			Username: username,
			Role:     role,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(ttl)),
			Issuer:    "racktempmonitor",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	signed, err := token.SignedString(secret())
	if err != nil {
		return "", fmt.Errorf("jwtutil: sign: %w", err)
	}
	return signed, nil
}

// Parse validates a JWT string and returns the embedded claims.
func Parse(tokenStr string) (*model.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("jwtutil: unexpected signing method: %v", t.Header["alg"])
		}
		return secret(), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("jwtutil: token expired")
		}
		return nil, fmt.Errorf("jwtutil: invalid token: %w", err)
	}

	c, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("jwtutil: invalid claims")
	}

	return &c.JWTClaims, nil
}
