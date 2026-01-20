package auth

import (
  "errors"
  "time"

  "github.com/Awerito/gofast/internal/config"
  "github.com/golang-jwt/jwt/v5"
)

var (
  ErrInvalidToken = errors.New("invalid token")
  ErrExpiredToken = errors.New("token has expired")
)

// Claims represents the JWT payload
type Claims struct {
  Username string   `json:"sub"`
  Scopes   []string `json:"scopes"`
  jwt.RegisteredClaims
}

// GenerateToken creates a new JWT token for a user
func GenerateToken(username string, scopes []string) (string, error) {
  claims := Claims{
    Username: username,
    Scopes:   scopes,
    RegisteredClaims: jwt.RegisteredClaims{
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.C.AccessTokenDuration)),
      IssuedAt:  jwt.NewNumericDate(time.Now()),
    },
  }

  token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
  return token.SignedString([]byte(config.C.SecretKey))
}

// ValidateToken parses and validates a JWT token
func ValidateToken(tokenString string) (*Claims, error) {
  token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
    if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
      return nil, ErrInvalidToken
    }
    return []byte(config.C.SecretKey), nil
  })

  if err != nil {
    if errors.Is(err, jwt.ErrTokenExpired) {
      return nil, ErrExpiredToken
    }
    return nil, ErrInvalidToken
  }

  claims, ok := token.Claims.(*Claims)
  if !ok || !token.Valid {
    return nil, ErrInvalidToken
  }

  return claims, nil
}
