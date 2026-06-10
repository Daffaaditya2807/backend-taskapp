package main

import (
	"backend-tcl/config"
	"backend-tcl/seeders"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	config.ConnectDatabase()

	if err := seeders.Run(config.DB); err != nil {
		log.Println("Seeder berhasil dijalankan")
	}
}
