package seeders

import (
	"backend-tcl/models"
	"errors"

	"gorm.io/gorm"
)

func SeedTasks(db *gorm.DB) error {
	var user models.User

	if err := db.Where("email = ?", "user@example.com").First(&user).Error; err != nil {
		return err
	}

	tasks := []models.Task{
		{
			UserID:      user.ID,
			Title:       "Belajar Golang",
			Description: "Memahami controller, model, dan route",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Membuat pagination",
			Description: "Menambahkan page, limit, dan search",
			Status:      "Done",
		},
		{
			UserID:      user.ID,
			Title:       "Membuat validasi request",
			Description: "Menambahkan binding required dan validasi input",
			Status:      "Done",
		},
		{
			UserID:      user.ID,
			Title:       "Merapikan response API",
			Description: "Menggunakan helper response agar format konsisten",
			Status:      "Done",
		},
		{
			UserID:      user.ID,
			Title:       "Membuat middleware auth",
			Description: "Memvalidasi JWT sebelum mengakses route protected",
			Status:      "Done",
		},
		{
			UserID:      user.ID,
			Title:       "Menambahkan role user",
			Description: "Menyimpan dan membaca role dari JWT claims",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Membuat seeder user",
			Description: "Menyiapkan data user awal untuk development",
			Status:      "Done",
		},
		{
			UserID:      user.ID,
			Title:       "Membuat seeder task",
			Description: "Menyiapkan data task contoh untuk pagination",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menguji register endpoint",
			Description: "Memastikan user baru bisa dibuat dengan password hash",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menguji login endpoint",
			Description: "Memastikan token JWT dibuat setelah login berhasil",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menguji create task",
			Description: "Memastikan task tersimpan untuk user yang login",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menguji update task",
			Description: "Memastikan hanya pemilik task yang bisa update",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menguji delete task",
			Description: "Memastikan task bisa dihapus oleh pemiliknya",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menulis dokumentasi endpoint",
			Description: "Mencatat route, request body, dan contoh response",
			Status:      "Pending",
		},
		{
			UserID:      user.ID,
			Title:       "Menjalankan go vet",
			Description: "Memeriksa potensi masalah umum di kode Go",
			Status:      "Pending",
		},
	}

	for _, task := range tasks {
		var existing models.Task

		err := db.
			Where("user_id = ? AND title = ?", task.UserID, task.Title).
			First(&existing).Error

		if err == nil {
			continue
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if err := db.Create(&task).Error; err != nil {
			return err
		}
	}

	return nil
}
