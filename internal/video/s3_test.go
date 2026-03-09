package video

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/config"
)

func TestNewS3Client(t *testing.T) {
	cfg := config.S3Config{
		Endpoint:      "http://localhost:9000",
		Bucket:        "videos",
		Region:        "us-east-1",
		AccessKey:     "minioadmin",
		SecretKey:     "minioadmin",
		PresignExpire: 15 * time.Minute,
	}

	client, err := NewS3Client(cfg)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.NotNil(t, client.client)
	assert.NotNil(t, client.presignClient)
	assert.Equal(t, "videos", client.bucket)
	assert.Equal(t, "http://localhost:9000", client.endpoint)
	assert.Equal(t, 15*time.Minute, client.presignTTL)
}

func TestNewS3Client_DefaultTTL(t *testing.T) {
	cfg := config.S3Config{
		Endpoint:  "http://localhost:9000",
		Bucket:    "videos",
		Region:    "us-east-1",
		AccessKey: "minioadmin",
		SecretKey: "minioadmin",
	}

	client, err := NewS3Client(cfg)
	require.NoError(t, err)
	assert.Equal(t, 15*time.Minute, client.presignTTL)
}
