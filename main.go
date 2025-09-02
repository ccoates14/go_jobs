package main

import (
	"github.com/gin-gonic/gin"
	"routes/routes"
)

func main() {
	r := gin.Default()
	routes.RegisterRoutes(r)
	r.Run(":8080") // localhost:8080
}