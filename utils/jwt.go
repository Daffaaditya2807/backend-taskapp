package utils

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateAccessToken(userID uint, email string, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    role,
		"exp":     AccessTokenExpiredAt().Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func GenerateToken(userID uint, email string, role string) (string, error) {
	return GenerateAccessToken(userID, email, role)
}

func AccessTokenExpiredAt() time.Time {
	expiredMinute, _ := strconv.Atoi(os.Getenv("JWT_ACCESS_EXPIRED_MINUTE"))
	if expiredMinute == 0 {
		expiredMinute = 480
	}

	return time.Now().Add(time.Minute * time.Duration(expiredMinute))
}

func GenerateRefreshToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func RefreshTokenExpiredAt() time.Time {
	expiredDay, _ := strconv.Atoi(os.Getenv("JWT_REFRESH_EXPIRED_DAY"))
	if expiredDay == 0 {
		expiredDay = 7
	}

	return time.Now().AddDate(0, 0, expiredDay)
}
