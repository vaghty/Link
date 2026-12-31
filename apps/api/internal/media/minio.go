package media

import (
	"bytes"
	"context"
	"io"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Buckets are provisioned separately and deny anonymous reads. API sessions
// guard downloads, so clients never receive reusable credentials or object URLs.
type minioStore struct{ client *minio.Client }

func objectStore() store {
	host := os.Getenv("MINIO_ENDPOINT")
	if host == "" {
		return nil
	}
	access, secret := os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY")
	if access == "" || secret == "" {
		panic("missing MinIO configuration")
	}
	client, err := minio.New(host, &minio.Options{
		Creds:  credentials.NewStaticV4(access, secret, ""),
		Secure: os.Getenv("MINIO_TLS") != "false",
	})
	if err != nil {
		panic("invalid MinIO configuration")
	}
	return minioStore{client}
}

func (m minioStore) put(ctx context.Context, bucket, key, mime string, data []byte) error {
	_, err := m.client.PutObject(ctx, bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: mime})
	return err
}
func (m minioStore) get(ctx context.Context, bucket, key string) ([]byte, error) {
	obj, err := m.client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	return io.ReadAll(io.LimitReader(obj, maxStored+1))
}
