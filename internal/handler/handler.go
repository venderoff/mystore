package handler

import (
	"crypto/subtle"
	"mystore/internal/config"
	"mystore/internal/storage"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
)

type Handler struct {
	cfg    *config.Config
	client *minio.Client
}

func Register(cfg *config.Config, client *minio.Client, r *gin.Engine) {

	h := &Handler{
		cfg:    cfg,
		client: client,
	}

	r.GET("/healthz", h.healthz)

	api := r.Group("/v1/api", h.auth())
	api.GET("/ping", ping)

	r.NoRoute(func(c *gin.Context) {

		fail(c, http.StatusNotFound, "route not found")
	})

}

func ping(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{"message": "PONG"})

}

func (h *Handler) healthz(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"message":    "healthy, up and running",
		"service":    "mystore",
		"time":       time.Now().Format(time.RFC3339),
		"workers":    h.cfg.DefaultWorkers,
		"maxworkers": h.cfg.MaxWorkers,
		"buckets":    storage.ListContents(h.client, c),
		"APIKey":     h.cfg.APIKey,
	})

}

func (h *Handler) auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if h.cfg.APIKey == "" {
			c.Next()
			return
		}
		got := c.GetHeader("X-API-Key")
		if subtle.ConstantTimeCompare([]byte(got), []byte(h.cfg.APIKey)) != 1 {
			fail(c, http.StatusUnauthorized, "invalid or missing API key")
			return
		}
		c.Next()
	}
}

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}
