package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime settings assembled from the environment.
type Config struct {
	Port      string
	DBPath    string
	StaticDir string

	// UploadDir is the on-disk location for uploaded item images.
	UploadDir string

	// ExpiryAfter is how long an OPEN item may stay before background auto-close.
	ExpiryAfter time.Duration

	// WorkerInterval is the cadence of the background expiry task.
	WorkerInterval time.Duration

	// MaxImageBytes caps the size of a single uploaded image.
	MaxImageBytes int64
}

// Load reads configuration from environment variables with safe defaults.
func Load() Config {
	return Config{
		Port:           getenv("PORT", "8080"),
		DBPath:         getenv("DB_PATH", "data/lostfound.db"),
		StaticDir:      getenv("STATIC_DIR", "web/static"),
		UploadDir:      getenv("UPLOAD_DIR", "data/uploads"),
		ExpiryAfter:    getDuration("EXPIRY_AFTER", 24*time.Hour),
		WorkerInterval: getDuration("WORKER_INTERVAL", time.Minute),
		MaxImageBytes:  getInt64("MAX_IMAGE_BYTES", 5<<20),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func getInt64(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}
