package utils

import (
	"time"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func getJWTSecret() string {
	if s := os.Getenv("JWT_SECRET"); s != "" {
		return s
	}
	return "secretdev"
}

func GenerateJWT(staffID, hospitalID int64) (string, error) {
	claims := jwt.MapClaims{
		"staff_id":    staffID,
		"hospital_id": hospitalID,
		"exp":         time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(getJWTSecret()))
}
