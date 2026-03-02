package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                string
	MaxRequestBodyBytes int64
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	maxBody := int64(1 << 20)
	if v := os.Getenv("MAX_REQUEST_BODY_BYTES"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			maxBody = n
		}
	}

	return Config{
		Port:                port,
		MaxRequestBodyBytes: maxBody,
	}
}
