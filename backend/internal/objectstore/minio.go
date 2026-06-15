package objectstore

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/url"
	"path"
	"strings"
	"time"

	"men/backend/internal/config"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOClient struct {
	client        *minio.Client
	bucket        string
	publicBaseURL string
}

func NewMinIO(cfg config.MinIOConfig) (Client, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("minio endpoint is required when minio is enabled")
	}
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("minio bucket is required when minio is enabled")
	}
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("minio access key and secret key are required when minio is enabled")
	}

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}

	if cfg.EnsureBucket {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		exists, err := client.BucketExists(ctx, cfg.Bucket)
		if err != nil {
			return nil, fmt.Errorf("check minio bucket: %w", err)
		}
		if !exists {
			if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{Region: cfg.Region}); err != nil {
				return nil, fmt.Errorf("create minio bucket: %w", err)
			}
			log.Printf("minio bucket %q created", cfg.Bucket)
		}
	}

	return &MinIOClient{
		client:        client,
		bucket:        cfg.Bucket,
		publicBaseURL: strings.TrimRight(cfg.PublicBaseURL, "/"),
	}, nil
}

func (c *MinIOClient) Upload(ctx context.Context, input UploadInput) (UploadResult, error) {
	if input.Reader == nil {
		return UploadResult{}, fmt.Errorf("upload reader is required")
	}

	key := strings.TrimLeft(input.Key, "/")
	if key == "" {
		key = buildObjectKey(input.Prefix, input.Filename, input.ContentType)
	} else if prefix := strings.Trim(input.Prefix, "/"); prefix != "" {
		key = path.Join(prefix, key)
	}

	contentType := input.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	size := input.Size
	if size < 0 {
		size = -1
	}

	_, err := c.client.PutObject(ctx, c.bucket, key, input.Reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return UploadResult{}, fmt.Errorf("put object: %w", err)
	}

	return UploadResult{
		Key: key,
		URL: c.ObjectURL(key),
	}, nil
}

func (c *MinIOClient) Delete(ctx context.Context, key string) error {
	key = strings.TrimLeft(key, "/")
	if key == "" {
		return fmt.Errorf("object key is required")
	}
	if err := c.client.RemoveObject(ctx, c.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("remove object: %w", err)
	}
	return nil
}

func (c *MinIOClient) ObjectURL(key string) string {
	key = strings.TrimLeft(key, "/")
	if c.publicBaseURL != "" {
		return c.publicBaseURL + "/" + key
	}
	return fmt.Sprintf("/%s/%s", c.bucket, key)
}

func buildObjectKey(prefix, filename, contentType string) string {
	ext := extensionFromFilename(filename)
	if ext == "" {
		ext = extensionFromContentType(contentType)
	}

	name := uuid.NewString()
	if ext != "" {
		name += ext
	}

	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		return name
	}
	return path.Join(prefix, name)
}

func extensionFromFilename(filename string) string {
	ext := strings.ToLower(path.Ext(filename))
	if ext == "" || len(ext) > 10 {
		return ""
	}
	return ext
}

func extensionFromContentType(contentType string) string {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "application/pdf":
		return ".pdf"
	default:
		return ""
	}
}

// UploadBytes uploads bytes with the given metadata.
func UploadBytes(ctx context.Context, client Client, input UploadInput, data []byte) (UploadResult, error) {
	if client == nil {
		return UploadResult{}, fmt.Errorf("object store is disabled")
	}
	input.Reader = bytes.NewReader(data)
	input.Size = int64(len(data))
	return client.Upload(ctx, input)
}

// ParseObjectKey extracts the object key from a stored URL or key path.
func ParseObjectKey(raw string, bucket string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") && !strings.HasPrefix(raw, "/") {
		return strings.TrimLeft(raw, "/")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return strings.TrimLeft(raw, "/")
	}

	key := strings.TrimLeft(parsed.Path, "/")
	if bucket != "" {
		prefix := bucket + "/"
		if strings.HasPrefix(key, prefix) {
			key = strings.TrimPrefix(key, prefix)
		}
	}
	return key
}
