package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port, Env, JWTSecret, DatabaseURL                          string
	MinioEndpoint, MinioPublicEndpoint, MinioAccessKey, MinioSecretKey, MinioBucket string
	MinioUseSSL                                                bool
	MaxUploadMB                                                int64
}

func Load() (Config, error) {
	c := Config{
		Port: get("APP_PORT", "8080"), Env: get("APP_ENV", "development"),
		JWTSecret: os.Getenv("JWT_SECRET"), DatabaseURL: os.Getenv("DATABASE_URL"),
		MinioEndpoint: get("MINIO_ENDPOINT", "localhost:9000"), MinioPublicEndpoint: get("MINIO_PUBLIC_ENDPOINT", "localhost:9000"), MinioAccessKey: get("MINIO_ACCESS_KEY", "minioadmin"),
		MinioSecretKey: get("MINIO_SECRET_KEY", "minioadmin123"), MinioBucket: get("MINIO_BUCKET", "product-images"),
		MaxUploadMB: 5,
	}
	if c.JWTSecret == "" || c.DatabaseURL == "" {
		return c, fmt.Errorf("JWT_SECRET and DATABASE_URL must be set")
	}
	if len(c.JWTSecret) < 32 {
		return c, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}
	ssl, err := strconv.ParseBool(get("MINIO_USE_SSL", "false"))
	if err != nil {
		return c, err
	}
	c.MinioUseSSL = ssl
	if n, err := strconv.ParseInt(get("MAX_UPLOAD_MB", "5"), 10, 64); err == nil && n > 0 {
		c.MaxUploadMB = n
	}
	return c, nil
}
func get(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
