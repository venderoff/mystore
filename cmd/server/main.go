package main

import (
	"context"
	"fmt"
	"log"
	"mystore/internal/config"
	"mystore/internal/handler"
	"mystore/internal/storage"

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

	client, err := storage.New(cfg.S3Endpoint, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Region, cfg.S3UsesSSL)

	if err != nil {
		log.Fatalf("storage %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = storage.EnsureBucketWithRetry(ctx, client, cfg.S3Bucket, cfg.S3Region, 5)
	cancel()
	if err != nil {
		log.Fatalf("bucket %v", err)
	}
	log.Printf("connected to S3 at %s, bucket %q ready", cfg.S3Bucket, cfg.S3Bucket)

	// r.GET("/healthz", func(c *gin.Context) {

	// 	c.JSON(http.StatusOK, gin.H{"message": "healthy, up and running",
	// 		"service":    "mystore",
	// 		"time":       time.Now().Format(time.RFC3339),
	// 		"workers":    cfg.DefaultWorkers,
	// 		"maxworkers": cfg.MaxWorkers,
	// 		"buckets":    storage.ListContents(client, c),
	// 	})

	// })

	handler.Register(cfg, client, r)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server %v", err)
	}

}
