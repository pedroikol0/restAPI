package main

import (
	"github.com/gin-gonic/gin"
	"main.go/db"
	"main.go/routes"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRouts(server)

	server.Run(":8080")
}
