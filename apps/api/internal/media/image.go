package media

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
)

var invalidImage = errors.New("invalid image")

// Decode headers first to bound pixel allocation. Re-encoding discards EXIF,
// location and appended bytes rather than exposing the uploaded file verbatim.
func scrub(raw []byte, mime string) ([]byte, error) {
	if len(raw) > maxBytes || http.DetectContentType(raw) != mime {
		return nil, invalidImage
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || mime != "image/"+format || cfg.Width < 1 || cfg.Height < 1 ||
		cfg.Width > 6000 || cfg.Height > 6000 || cfg.Width*cfg.Height > 12_000_000 {
		return nil, invalidImage
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, invalidImage
	}
	var buf bytes.Buffer
	switch format {
	case "jpeg":
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	case "png":
		err = png.Encode(&buf, img)
	default:
		return nil, invalidImage
	}
	if err != nil || buf.Len() > maxStored {
		return nil, invalidImage
	}
	return buf.Bytes(), nil
}
