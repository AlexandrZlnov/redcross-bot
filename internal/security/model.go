package security

import (
	"github.com/golang-jwt/jwt/v5"
)

type UserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type User struct {
	Username     string
	PasswordHash string
	RefreshToken string
}
