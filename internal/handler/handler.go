package handler

import (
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

}

func (h *Handler) healthz(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"message":    "healthy, up and running",
		"service":    "mystore",
		"time":       time.Now().Format(time.RFC3339),
		"workers":    h.cfg.DefaultWorkers,
		"maxworkers": h.cfg.MaxWorkers,
		"buckets":    storage.ListContents(h.client, c),
	})

}
