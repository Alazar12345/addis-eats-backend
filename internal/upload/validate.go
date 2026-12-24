package upload

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
)

const (
	MaxUploadBytes = 5 << 20 // 5 MB
	MaxMemoryBytes = 2 << 20 // 2 MB
	MaxDimension   = 4000
)

var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

var (
	ErrUnsupportedType = errors.New("must be a JPEG, PNG or WebP")
	ErrImageDimensions = errors.New("image dimensions must not exceed 4000x4000")
)

type Result struct {
	Key         string
	ContentType string
	Ext         string
}

// ValidateAndGenerateKey sniffs the real content type, checks it against the
// whitelist, validates image dimensions for JPEG/PNG via DecodeConfig, rewinds
// the reader back to 0, and returns a sharded crypto/rand storage key.
func ValidateAndGenerateKey(rs io.ReadSeeker) (Result, error) {
	buf := make([]byte, 512)
	n, err := rs.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return Result{}, err
	}
	actual := http.DetectContentType(buf[:n])
	ext, ok := allowedTypes[actual]
	if !ok {
		return Result{}, ErrUnsupportedType
	}
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return Result{}, err
	}

	if actual == "image/jpeg" || actual == "image/png" {
		cfg, _, err := image.DecodeConfig(rs)
		if err != nil {
			return Result{}, ErrUnsupportedType
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxDimension || cfg.Height > MaxDimension {
			return Result{}, ErrImageDimensions
		}
		if _, err := rs.Seek(0, io.SeekStart); err != nil {
			return Result{}, err
		}
	}

	id := newID()
	key := "dishes/" + id[:2] + "/" + id + ext
	return Result{
		Key:         key,
		ContentType: actual,
		Ext:         ext,
	}, nil
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}
