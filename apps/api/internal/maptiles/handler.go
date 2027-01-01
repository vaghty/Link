package maptiles

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	defaultBucket  = "vaghty-maps"
	defaultObject  = "iran.pmtiles"
)

type TileHandler struct {
	client    *minio.Client
	bucket    string
	object    string
}

func NewTileHandler() (*TileHandler, error) {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	accessKey := os.Getenv("MINIO_ACCESS_KEY")
	secretKey := os.Getenv("MINIO_SECRET_KEY")
	useSSL := os.Getenv("MINIO_USE_SSL") == "true"
	bucket := os.Getenv("MINIO_BUCKET")
	if bucket == "" {
		bucket = defaultBucket
	}
	object := os.Getenv("PMTILES_OBJECT")
	if object == "" {
		object = defaultObject
	}

	if endpoint == "" || accessKey == "" || secretKey == "" {
		return nil, nil // Not configured
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	return &TileHandler{
		client:    client,
		bucket:    bucket,
		object:    object,
	}, nil
}

func (h *TileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.client == nil {
		http.Error(w, "map tiles not configured", http.StatusServiceUnavailable)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/tiles/")
	if path == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	obj, err := h.client.GetObject(r.Context(), h.bucket, h.object, minio.GetObjectOptions{})
	if err != nil {
		http.Error(w, "tile not found", http.StatusNotFound)
		return
	}
	defer obj.Close()

	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Type", "application/x-protobuf")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")

	http.ServeContent(w, r, "tile.pbf", time.Time{}, obj)
}
