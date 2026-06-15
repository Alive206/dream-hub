package objectstore

import (
	"context"
	"io"
)

type UploadInput struct {
	Key         string
	Prefix      string
	Reader      io.Reader
	Size        int64
	ContentType string
	Filename    string
}

type UploadResult struct {
	Key string
	URL string
}

type Client interface {
	Upload(ctx context.Context, input UploadInput) (UploadResult, error)
	Delete(ctx context.Context, key string) error
	ObjectURL(key string) string
}
