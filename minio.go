package storage

import (
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"time"
)

type Store struct {
	Client *minio.Client
	Bucket string
}

func New(endpoint, access, secret, bucket string, ssl bool) (*Store, error) {
	c, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(access, secret, ""), Secure: ssl})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var lastErr error
	for attempt := 0; attempt < 15; attempt++ {
		exists, checkErr := c.BucketExists(ctx, bucket)
		if checkErr == nil {
			if !exists {
				if makeErr := c.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); makeErr != nil {
					lastErr = makeErr
				} else {
					return &Store{Client: c, Bucket: bucket}, nil
				}
			} else {
				return &Store{Client: c, Bucket: bucket}, nil
			}
		} else {
			lastErr = checkErr
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("minio is unavailable: %w", lastErr)
		case <-time.After(3 * time.Second):
		}
	}
	return nil, fmt.Errorf("minio is unavailable: %w", lastErr)
}
func (s *Store) Put(ctx context.Context, key, contentType string, r io.Reader, size int64) error {
	_, err := s.Client.PutObject(ctx, s.Bucket, key, r, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}
func (s *Store) Delete(ctx context.Context, key string) error {
	return s.Client.RemoveObject(ctx, s.Bucket, key, minio.RemoveObjectOptions{})
}
func (s *Store) URL(ctx context.Context, key string) (string, error) {
	u, err := s.Client.PresignedGetObject(ctx, s.Bucket, key, 60*60*time.Second, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
func Key(productID int64, filename string) string {
	return fmt.Sprintf("products/%d/%s", productID, filename)
}
