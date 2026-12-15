
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Store struct {
	Client         *minio.Client
	Bucket         string
	PublicEndpoint string
	Secure         bool
}

func New(endpoint, publicEndpoint, access, secret, bucket string, ssl bool) (*Store, error) {
	c, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(access, secret, ""),
		Secure: ssl,
	})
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
					exists = true
				}
			}

			if exists {
				policy := map[string]interface{}{
					"Version": "2012-10-17",
					"Statement": []interface{}{
						map[string]interface{}{
							"Effect": "Allow",
							"Principal": map[string]interface{}{
								"AWS": []string{"*"},
							},
							"Action": []string{"s3:GetObject"},
							"Resource": []string{
								fmt.Sprintf("arn:aws:s3:::%s/*", bucket),
							},
						},
					},
				}

				policyJSON, err := json.Marshal(policy)
				if err != nil {
					return nil, err
				}

				if err := c.SetBucketPolicy(ctx, bucket, string(policyJSON)); err != nil {
					return nil, fmt.Errorf("cannot set public bucket policy: %w", err)
				}

				return &Store{
					Client:         c,
					Bucket:         bucket,
					PublicEndpoint: publicEndpoint,
					Secure:         ssl,
				}, nil
			}
		} else {
			lastErr = checkErr
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("storage is unavailable: %w", lastErr)
		case <-time.After(3 * time.Second):
		}
	}

	return nil, fmt.Errorf("storage is unavailable: %w", lastErr)
}

func (s *Store) Put(ctx context.Context, key, contentType string, r io.Reader, size int64) error {
	_, err := s.Client.PutObject(
		ctx,
		s.Bucket,
		key,
		r,
		size,
		minio.PutObjectOptions{ContentType: contentType},
	)
	return err
}

func (s *Store) Delete(ctx context.Context, key string) error {
	return s.Client.RemoveObject(ctx, s.Bucket, key, minio.RemoveObjectOptions{})
}

func (s *Store) URL(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	scheme := "http"
	if s.Secure {
		scheme = "https"
	}

	endpoint := strings.TrimRight(s.PublicEndpoint, "/")

	return fmt.Sprintf("%s://%s/%s/%s", scheme, endpoint, s.Bucket, key), nil
}

func Key(productID int64, filename string) string {
	return fmt.Sprintf("products/%d/%s", productID, filename)
}
