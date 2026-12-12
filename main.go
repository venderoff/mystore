package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"message": "healthy, up and running",
			"service": "mystore",
			"time":    time.Now().Format(time.RFC3339),
		})

	})

	r.Run(":8080")

}
