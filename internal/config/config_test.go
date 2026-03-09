package config

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	cfg, err := Load(filepath.Join("..", "..", "configs", "config.yaml"))
	require.NoError(t, err)

	assert.Equal(t, 8080, cfg.Server.Port)

	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, "video_hub", cfg.Database.Name)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "postgres", cfg.Database.Password)
	assert.Equal(t, 25, cfg.Database.MaxOpenConns)
	assert.Equal(t, 5, cfg.Database.MaxIdleConns)

	assert.Equal(t, "localhost:6379", cfg.Redis.Addr)

	assert.Equal(t, "dev-secret-change-in-production", cfg.JWT.Secret)
	assert.Equal(t, 24*time.Hour, cfg.JWT.Expire)

	assert.Equal(t, "http://localhost:9000", cfg.S3.Endpoint)
	assert.Equal(t, "video-hub", cfg.S3.Bucket)
	assert.Equal(t, "us-east-1", cfg.S3.Region)
	assert.Equal(t, "minioadmin", cfg.S3.AccessKey)
	assert.Equal(t, "minioadmin", cfg.S3.SecretKey)
	assert.Equal(t, 15*time.Minute, cfg.S3.PresignExpire)

	assert.Equal(t, "configs/casbin_model.conf", cfg.Casbin.ModelPath)
}

func TestLoadEnvOverride(t *testing.T) {
	t.Setenv("DATABASE_PASSWORD", "env-override-password")

	cfg, err := Load(filepath.Join("..", "..", "configs", "config.yaml"))
	require.NoError(t, err)

	assert.Equal(t, "env-override-password", cfg.Database.Password)
}

func TestLoadFileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	require.Error(t, err)
}

func TestDSN(t *testing.T) {
	db := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Name:     "video_hub",
		User:     "postgres",
		Password: "postgres",
	}

	want := "postgres://postgres:postgres@localhost:5432/video_hub?sslmode=disable"
	assert.Equal(t, want, db.DSN())
}
