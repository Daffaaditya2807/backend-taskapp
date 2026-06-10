package main

import (
	"os"

	"backend-tcl/config"
	"backend-tcl/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	config.ConnectDatabase()

	router := gin.Default()

	routes.SetupRoutes(router)
	host := os.Getenv("APP_HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	router.Run(host + ":" + port)
}
