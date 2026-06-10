package middleware

import (
	"os"
	"strings"

	"backend-tcl/config"
	"backend-tcl/helpers"
	"backend-tcl/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			helpers.Unauthorized(c, "Token tidak ditemukan", nil)
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			helpers.Unauthorized(c, "Token tidak valid", nil)
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			helpers.Unauthorized(c, "Token claims tidak valid", nil)
			c.Abort()
			return
		}

		var blacklistedTokenCount int64

		if err := config.DB.
			Model(&models.BlacklistedToken{}).
			Where("token = ?", tokenString).
			Count(&blacklistedTokenCount).Error; err != nil {
			helpers.ServerError(c, "Gagal mengecek token", gin.H{
				"error": err.Error(),
			})
			c.Abort()
			return
		}

		if blacklistedTokenCount > 0 {
			helpers.Unauthorized(c, "Token sudah logout", nil)
			c.Abort()
			return
		}

		c.Set("token_string", tokenString)
		c.Set("user_id", claims["user_id"])
		c.Set("email", claims["email"])
		c.Set("role", claims["role"])

		c.Next()
	}
}
