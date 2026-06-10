package seeders

import "gorm.io/gorm"

func Run(db *gorm.DB) error {
	if err := SeedUsers(db); err != nil {
		return err
	}

	if err := SeedTasks(db); err != nil {
		return err
	}

	return nil
}
