package main

import (
	"fmt"
	"log"
	config "mystore/internal"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	fmt.Printf("S3 access, S3 key, workers, max workers %s,%s,%d,%d", cfg.S3AccessKey, cfg.S3SecretKey, cfg.DefaultWorkers, cfg.MaxWorkers)

	gin.SetMode(cfg.GinMode)
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"message": "healthy, up and running",
			"service":    "mystore",
			"time":       time.Now().Format(time.RFC3339),
			"workers":    cfg.DefaultWorkers,
			"maxworkers": cfg.MaxWorkers,
		})

	})

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server %v", err)
	}

}
