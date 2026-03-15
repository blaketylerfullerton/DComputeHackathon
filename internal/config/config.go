package config

import (
	"os"
	"time"
)

type Config struct {
	APIAddr         string
	RedisAddr       string
	DatabaseURL     string
	JobTimeout      time.Duration
	KernelImagePath string
	RootfsImagePath string
}

func Load() Config {
	cfg := Config{
		APIAddr:         envOrDefault("API_ADDR", ":8080"),
		RedisAddr:       envOrDefault("REDIS_ADDR", "localhost:6379"),
		DatabaseURL:     envOrDefault("DATABASE_URL", "postgres://dcompute:dcompute@localhost:5432/dcompute?sslmode=disable"),
		KernelImagePath: envOrDefault("KERNEL_IMAGE_PATH", "/var/lib/dcompute/vmlinux"),
		RootfsImagePath: envOrDefault("ROOTFS_IMAGE_PATH", "/var/lib/dcompute/rootfs.ext4"),
	}

	timeout, err := time.ParseDuration(envOrDefault("JOB_TIMEOUT", "30s"))
	if err != nil {
		timeout = 30 * time.Second
	}
	cfg.JobTimeout = timeout

	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
