package upload

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"
)

func makeTinyPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestValidateAndGenerateKey(t *testing.T) {
	t.Run("valid PNG rewinds reader and shards key", func(t *testing.T) {
		raw := makeTinyPNG(t, 10, 10)
		rs := bytes.NewReader(raw)

		res, err := ValidateAndGenerateKey(rs)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ContentType != "image/png" || res.Ext != ".png" {
			t.Fatalf("got type=%q ext=%q", res.ContentType, res.Ext)
		}
		if !strings.HasPrefix(res.Key, "dishes/") || !strings.HasSuffix(res.Key, ".png") {
			t.Fatalf("unexpected key: %q", res.Key)
		}
		got, _ := io.ReadAll(rs)
		if !bytes.Equal(got, raw) {
			t.Fatal("reader was not rewound to start")
		}
	})

	t.Run("text file disguised as jpg rejected", func(t *testing.T) {
		rs := bytes.NewReader([]byte("#!/bin/sh\necho pwned\n"))
		if _, err := ValidateAndGenerateKey(rs); err != ErrUnsupportedType {
			t.Fatalf("got err=%v, want ErrUnsupportedType", err)
		}
	})

	t.Run("SVG rejected", func(t *testing.T) {
		rs := bytes.NewReader([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
		if _, err := ValidateAndGenerateKey(rs); err != ErrUnsupportedType {
			t.Fatalf("got err=%v, want ErrUnsupportedType", err)
		}
	})
}
