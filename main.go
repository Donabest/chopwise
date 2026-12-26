package main

import (
	"chopwise/db"
	"chopwise/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	db.DBInit()
	server := gin.Default()

	routes.RegisteredRoutes(server)

	err := server.Run(":8080")

	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
