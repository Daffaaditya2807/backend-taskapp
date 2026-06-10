package seeders

import (
	"backend-tcl/models"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB) error {
	users := []models.User{
		{
			Name:  "Admin",
			Email: "admin@example.com",
			Role:  "admin",
		},
		{
			Name:  "User",
			Email: "user@example.com",
			Role:  "user",
		},
	}

	for _, user := range users {
		var existing models.User

		err := db.Where("email = ?", user.Email).First(&existing).Error
		if err == nil {
			continue
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte("password123"),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return err
		}

		user.Password = string(hashedPassword)

		if err := db.Create(&user).Error; err != nil {
			return err
		}
	}

	return nil
}
