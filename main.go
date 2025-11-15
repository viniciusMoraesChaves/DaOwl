package main

import (
	"os"

	"DaOwl/api"
	"DaOwl/api/databases"

	"github.com/gin-gonic/gin"
)

func main() {

	databases.ConnectDB()

	r := gin.Default()

	api.SetupRouter(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
