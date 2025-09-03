package main

import (
	"github.com/gin-gonic/gin"
	"github.com/ccoates14/go_jobs/routes"
)

func main() {
	r := gin.Default()
	routes.RegisterRoutes(r)
	r.Run(":8080") // localhost:8080
}