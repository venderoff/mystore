package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

type Config struct {
	Port           string
	GinMode        string
	S3Endpoint     string
	S3AccessKey    string
	S3SecretKey    string
	S3Bucket       string
	S3Region       string
	S3UsesSSL      bool
	ImagesRoot     string
	DefaultWorkers int
	MaxWorkers     int
	APIKey         string
}

func Load() (*Config, error) {

	useSSL, err := getBool("S3_USE_SSL", false)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Port:           getString("PORT", "8080"),
		GinMode:        getString("GIN_MODE", "debug"),
		S3Endpoint:     getString("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey:    os.Getenv("S3_ACCESS_KEY"),
		S3SecretKey:    os.Getenv("S3_SECRET_KEY"),
		S3Bucket:       getString("S3_BUCKET", "images"),
		S3Region:       getString("S3_REGION", "us-east-1"),
		S3UsesSSL:      useSSL,
		ImagesRoot:     getString("IMAGES_ROOT", "./images"),
		DefaultWorkers: getInt("DEFAULT_WORKERS", 4),
		MaxWorkers:     getInt("MAX_WORKERS", 16),
		APIKey:         os.Getenv("API_KEY"),
	}

	if cfg.S3AccessKey == "" || cfg.S3SecretKey == "" {
		return nil, fmt.Errorf("S3 Access Key and S3 Secret Key both required")
	}
	return cfg, nil

}

func getString(key, def string) string {

	v := os.Getenv(key)
	if v != "" {
		return v
	}
	return def
}

func getBool(key string, def bool) (bool, error) {

	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}

	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s should be true of false got %q: %w", key, v, err)
	}
	return b, nil
}

func getInt(key string, value int) int {

	k := os.Getenv(key)

	kint, err := strconv.Atoi(k)
	if err != nil {
		log.Fatalf("%s must be a whole number got %q", key, k)
		return value
	}

	return kint

}
