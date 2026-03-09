// Package video handles video management and S3 presigned URL generation.
package video

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ethanwang/video-hub/internal/config"
)

// S3Client wraps the AWS S3 client for presigned URL generation.
type S3Client struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
	endpoint      string
	presignTTL    time.Duration
}

// NewS3Client creates an S3 client configured for MinIO/S3-compatible storage.
func NewS3Client(cfg config.S3Config) (*S3Client, error) {
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(cfg.Endpoint),
		Region:       cfg.Region,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		UsePathStyle: true,
	})

	ttl := cfg.PresignExpire
	if ttl == 0 {
		ttl = 15 * time.Minute
	}

	return &S3Client{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		bucket:        cfg.Bucket,
		endpoint:      cfg.Endpoint,
		presignTTL:    ttl,
	}, nil
}

// GeneratePresignURL creates a PUT presigned URL for uploading an object.
// It returns the presigned upload URL and the permanent file URL.
func (c *S3Client) GeneratePresignURL(key, contentType string) (uploadURL, fileURL string, err error) {
	result, err := c.presignClient.PresignPutObject(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(c.presignTTL))
	if err != nil {
		return "", "", fmt.Errorf("presign put object: %w", err)
	}

	fileURL = fmt.Sprintf("%s/%s/%s", c.endpoint, c.bucket, key)
	return result.URL, fileURL, nil
}
