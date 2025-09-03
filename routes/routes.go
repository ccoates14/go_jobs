package routes

import (
	"github.com/gin-gonic/gin"
	"net/http"
)


/*
	BE:
	1. Need simple way to upload go files
	2. Need endpoint to list out all jobs
	3. Endpoint to list out currently running jobs
	4. Endpoint to kill currently running job
	5. Endpoint to start a job
	6. Track status of jobs that ran and their status
	7. Endpoint to list out jobs that have run in the past and info
*/

func RegisterRoutes(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, Gin!"})
	})


	//get list of existing files to run
	r.GET("/list", func(c *gin.Context) {
		data := []string{"apple", "banana", "cherry"}
		c.JSON(http.StatusOK, data)
	})

	//get list of previously run jobs
	r.GET("/previous_jobs", func(c *gin.Context) {
		data := map[string]string{
			"first":  "apple",
			"second": "banana",
			"third":  "cherry",
		}
		c.JSON(http.StatusOK, data)
	})

}