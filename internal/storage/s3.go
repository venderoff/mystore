package storage

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func New(endpoint, accessKey, secretKey, region string, useSSL bool) (*minio.Client, error) {

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
		Region: region})

	if err != nil {
		return nil, fmt.Errorf("Create S3 error %w", err)
	}
	return client, nil
}

func EnsureBucket(ctx context.Context, c *minio.Client, bucket, region string) error {
	exists, err := c.BucketExists(ctx, bucket)
	if err != nil {
		return fmt.Errorf("check bucket %q, %w", bucket, err)
	}
	if exists {
		return nil
	}

	if err := c.MakeBucket(ctx, bucket, minio.MakeBucketOptions{
		Region: region,
	}); err != nil {
		return fmt.Errorf("Erro while createing bucket %w", err)
	}

	return nil
}

func EnsureBucketWithRetry(ctx context.Context, c *minio.Client, bucket, region string, attempts int) error {

	var err error
	for i := 1; i < attempts; i++ {

		err := EnsureBucket(ctx, c, bucket, region)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		time.Sleep(time.Duration(i) * time.Second)

	}
	return fmt.Errorf("After %d attempts:%w ", attempts, err)

}

func ListContents(m *minio.Client, c context.Context) map[int]string {

	bList, err := m.ListBuckets(c)

	if err != nil {
		log.Fatalf("Error while listing bucket %w", err)
		return nil
	}

	result := make(map[int]string)

	for k, v := range bList {

		result[k] = v.Name
	}
	return result

}
