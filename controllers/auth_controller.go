package controllers

import (
	"backend-tcl/config"
	"backend-tcl/helpers"
	"backend-tcl/models"
	"backend-tcl/utils"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshTokenInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func Register(c *gin.Context) {
	var input RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.BadRequest(c, "Data tidak valid", gin.H{
			"error": err.Error(),
		})
		return
	}

	var existingUser models.User

	if err := config.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		helpers.Conflict(c, "Email sudah digunakan", nil)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		helpers.ServerError(c, "Gagal mengenkripsi password", nil)
		return
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	if err := config.DB.Create(&user).Error; err != nil {
		helpers.ServerError(c, "Gagal membuat user", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Created(c, "Register berhasil", gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
	})
}

func Login(c *gin.Context) {
	var input LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.BadRequest(c, "Data tidak valid", gin.H{
			"error": err.Error(),
		})
		return
	}

	var user models.User

	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		helpers.Unauthorized(c, "Email atau password salah", nil)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		helpers.Unauthorized(c, "Email atau password salah", nil)
		return
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		helpers.ServerError(c, "Gagal membuat access token", gin.H{
			"error": err.Error(),
		})
		return
	}

	refreshTokenString, err := utils.GenerateRefreshToken()
	if err != nil {
		helpers.ServerError(c, "Gagal membuat refresh token", gin.H{
			"error": err.Error(),
		})
		return
	}

	refreshToken := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenString,
		ExpiresAt: utils.RefreshTokenExpiredAt(),
	}

	if err := config.DB.Create(&refreshToken).Error; err != nil {
		helpers.ServerError(c, "Gagal menyimpan refresh token", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Success(c, "Login berhasil", gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshTokenString,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func Logout(c *gin.Context) {
	var input RefreshTokenInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.BadRequest(c, "Data tidak valid", gin.H{
			"error": err.Error(),
		})
		return
	}

	accessTokenValue, exists := c.Get("token_string")
	accessToken, ok := accessTokenValue.(string)
	if !exists || !ok {
		helpers.Unauthorized(c, "Access token tidak valid", nil)
		return
	}

	var refreshToken models.RefreshToken

	if err := config.DB.
		Where("token = ? AND revoked_at IS NULL", input.RefreshToken).
		First(&refreshToken).Error; err != nil {
		helpers.Unauthorized(c, "Refresh token tidak valid", nil)
		return
	}

	userID := uint(c.GetFloat64("user_id"))
	if refreshToken.UserID != userID {
		helpers.Unauthorized(c, "Refresh token tidak valid", nil)
		return
	}

	revokedAt := time.Now()

	blacklistedToken := models.BlacklistedToken{
		Token:     accessToken,
		ExpiresAt: utils.AccessTokenExpiredAt(),
	}

	if err := config.DB.Create(&blacklistedToken).Error; err != nil {
		helpers.ServerError(c, "Gagal blacklist access token", gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := config.DB.Model(&refreshToken).Update("revoked_at", revokedAt).Error; err != nil {
		helpers.ServerError(c, "Gagal logout", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Success(c, "Logout berhasil", nil)
}

func RefreshToken(c *gin.Context) {
	var input RefreshTokenInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.BadRequest(c, "Data tidak valid", gin.H{
			"error": err.Error(),
		})
		return
	}

	var refreshToken models.RefreshToken

	if err := config.DB.
		Where("token = ? AND revoked_at IS NULL", input.RefreshToken).
		First(&refreshToken).Error; err != nil {
		helpers.Unauthorized(c, "Refresh token tidak valid", nil)
		return
	}

	if time.Now().After(refreshToken.ExpiresAt) {
		helpers.Unauthorized(c, "Refresh token sudah expired", nil)
		return
	}

	var user models.User

	if err := config.DB.First(&user, refreshToken.UserID).Error; err != nil {
		helpers.Unauthorized(c, "User tidak ditemukan", nil)
		return
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		helpers.ServerError(c, "Gagal membuat access token", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Success(c, "Refresh token berhasil", gin.H{
		"access_token": accessToken,
	})
}
