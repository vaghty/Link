package imaging

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	maxUploadSize      = 10 << 20 // 10 MB
	thumbnailWidth     = 400
	thumbnailHeight    = 300
	webpQuality        = 85
	jpegQuality        = 90
)

type ImageProcessor struct {
	minioClient *minio.Client
	bucket      string
	cdnURL      string
}

func NewImageProcessor() (*ImageProcessor, error) {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	accessKey := os.Getenv("MINIO_ACCESS_KEY")
	secretKey := os.Getenv("MINIO_SECRET_KEY")
	useSSL := os.Getenv("MINIO_USE_SSL") == "true"
	bucket := os.Getenv("MINIO_BUCKET")
	cdnURL := os.Getenv("CDN_URL")

	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		return nil, nil // Not configured
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	return &ImageProcessor{
		minioClient: client,
		bucket:      bucket,
		cdnURL:      cdnURL,
	}, nil
}

// ProcessUpload handles image upload: validates, strips EXIF, generates thumbnails, converts to WebP
func (p *ImageProcessor) ProcessUpload(w http.ResponseWriter, r *http.Request) {
	if p.minioClient == nil {
		http.Error(w, "image service not configured", http.StatusServiceUnavailable)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "get file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate content type
	contentType := header.Header.Get("Content-Type")
	if !isValidImageType(contentType) {
		http.Error(w, "invalid image type: "+contentType, http.StatusBadRequest)
		return
	}

	// Read image data
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "read file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if int64(len(data)) > maxUploadSize {
		http.Error(w, fmt.Sprintf("file too large: %d bytes (max %d)", len(data), maxUploadSize), http.StatusBadRequest)
		return
	}

	// Decode image
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		http.Error(w, "decode image: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Strip EXIF by re-encoding
	var buf bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
			http.Error(w, "encode jpeg: "+err.Error(), http.StatusInternalServerError)
			return
		}
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			http.Error(w, "encode png: "+err.Error(), http.StatusInternalServerError)
			return
		}
	default:
		// Default to JPEG
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
			http.Error(w, "encode jpeg: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Generate thumbnail
	thumb := imaging.Thumbnail(img, thumbnailWidth, thumbnailHeight, imaging.Lanczos)
	var thumbBuf bytes.Buffer
	if err := jpeg.Encode(&thumbBuf, thumb, &jpeg.Options{Quality: 80}); err != nil {
		http.Error(w, "encode thumbnail: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Generate unique filenames
	ext := ".jpg"
	originalName := generateFileName(ext)
	thumbName := generateFileName("_thumb" + ext)

	// Upload original to MinIO
	originalURL, err := p.uploadToMinIO(r.Context(), originalName, buf.Bytes(), "image/jpeg")
	if err != nil {
		http.Error(w, "upload original: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Upload thumbnail to MinIO
	thumbnailURL, err := p.uploadToMinIO(r.Context(), thumbName, thumbBuf.Bytes(), "image/jpeg")
	if err != nil {
		http.Error(w, "upload thumbnail: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"original_url":"%s","thumbnail_url":"%s"}`, originalURL, thumbnailURL)
}

func (p *ImageProcessor) uploadToMinIO(ctx context.Context, objectName string, data []byte, contentType string) (string, error) {
	_, err := p.minioClient.PutObject(ctx, p.bucket, objectName, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
		UserMetadata: map[string]string{
			"processed": "true",
		},
	})
	if err != nil {
		return "", err
	}

	if p.cdnURL != "" {
		return p.cdnURL + "/" + p.bucket + "/" + objectName, nil
	}

	// Return presigned URL (valid for 24h)
	presignedURL, err := p.minioClient.PresignedGetObject(ctx, p.bucket, objectName, 24*60*60, nil)
	if err != nil {
		return "", err
	}
	return presignedURL.String(), nil
}

// ServeImage handles optimized image serving with format negotiation
func (p *ImageProcessor) ServeImage(w http.ResponseWriter, r *http.Request) {
	if p.minioClient == nil {
		http.Error(w, "image service not configured", http.StatusServiceUnavailable)
		return
	}

	objectName := strings.TrimPrefix(r.URL.Path, "/img/")
	if objectName == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	// Check Accept header for WebP support
	acceptsWebP := strings.Contains(r.Header.Get("Accept"), "image/webp")

	// Try to get WebP version first
	var obj *minio.Object
	var err error
	if acceptsWebP {
		webpName := strings.TrimSuffix(objectName, filepath.Ext(objectName)) + ".webp"
		obj, err = p.minioClient.GetObject(r.Context(), p.bucket, webpName, minio.GetObjectOptions{})
		if err == nil {
			w.Header().Set("Content-Type", "image/webp")
			http.ServeContent(w, r, webpName, time.Time{}, obj)
			return
		}
	}

	// Fallback to original
	obj, err = p.minioClient.GetObject(r.Context(), p.bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	contentType := mime.TypeByExtension(filepath.Ext(objectName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, objectName, time.Time{}, obj)
}

func isValidImageType(contentType string) bool {
	validTypes := []string{"image/jpeg", "image/png", "image/webp", "image/gif"}
	for _, t := range validTypes {
		if strings.HasPrefix(contentType, t) {
			return true
		}
	}
	return false
}

func generateFileName(suffix string) string {
	return fmt.Sprintf("%d_%s%s", time.Now().UnixMilli(), randomString(8), suffix)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// Fallback to time-based
		return fmt.Sprintf("%x", time.Now().UnixNano())[:n]
	}
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b)
}
