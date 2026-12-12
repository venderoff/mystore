package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"message": "healthy, up and running", "service": "mystore"})

	})

	r.Run(":8080")

}
