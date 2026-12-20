package blobstore

import (
	"context"
	"errors"
	"io"
	"time"

	"cloud.google.com/go/storage"

	"github.com/coding-shenanigans/alchemist-service/internal/config"
)

const (
	uploadTimeout = 30 * time.Second
	deleteTimeout = 30 * time.Second
	cacheControl  = "public, max-age=86400" // 1 day
)

type CloudStorage struct {
	bucket *storage.BucketHandle
}

func NewCloudStorage(ctx context.Context) (*CloudStorage, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	return &CloudStorage{
		bucket: client.Bucket(config.StorageBucketName),
	}, nil
}

// Uploads an object to the Cloud Storage bucket.
func (s *CloudStorage) Upload(
	ctx context.Context,
	object io.Reader,
	objectName string,
	contentType string,
) error {
	ctx, cancel := context.WithTimeout(ctx, uploadTimeout)
	defer cancel()

	w := s.bucket.Object(objectName).
		If(storage.Conditions{DoesNotExist: true}).
		NewWriter(ctx)
	w.ContentType = contentType
	w.CacheControl = cacheControl

	if _, err := io.Copy(w, object); err != nil {
		cancel()
		_ = w.Close()
		return err
	}

	if err := w.Close(); err != nil {
		return err
	}

	return nil
}

// Deletes an object from the Cloud Storage bucket.
func (s *CloudStorage) Delete(ctx context.Context, objectName string) error {
	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	err := s.bucket.Object(objectName).Delete(ctx)
	if err != nil && !errors.Is(err, storage.ErrObjectNotExist) {
		return err
	}

	return nil
}
