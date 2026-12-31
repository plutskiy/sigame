package avatar

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func pngOf(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{255, 117, 24, 255})
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func TestNormalize(t *testing.T) {
	out, err := Normalize(pngOf(64, 64))
	if err != nil {
		t.Fatalf("Normalize(png) error = %v", err)
	}
	if _, format, err := image.DecodeConfig(bytes.NewReader(out)); err != nil || format != "jpeg" {
		t.Fatalf("result format = %q, err = %v; want jpeg", format, err)
	}

	if _, err := Normalize([]byte("<script>alert(1)</script>")); err != ErrNotImage {
		t.Errorf("Normalize(text) error = %v, want ErrNotImage", err)
	}
	if _, err := Normalize(pngOf(MaxSide+1, 10)); err != ErrTooLarge {
		t.Errorf("Normalize(huge) error = %v, want ErrTooLarge", err)
	}
}

func TestStore_ReplacesPerSession(t *testing.T) {
	s := NewStore()
	id1, err := s.Put("sess", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	id2, _ := s.Put("sess", []byte("b"))
	if id1 == id2 {
		t.Fatal("new upload must get a new ID (cache busting)")
	}
	if _, ok := s.Get(id1); ok {
		t.Error("old avatar should be removed after replacement")
	}
	if data, ok := s.Get(id2); !ok || string(data) != "b" {
		t.Errorf("Get(new) = %q, %v", data, ok)
	}
	if got := s.URL("sess"); got != URLFor(id2) {
		t.Errorf("URL = %q, want %q", got, URLFor(id2))
	}
	if got := s.URL("other"); got != "" {
		t.Errorf("URL(other) = %q, want empty", got)
	}
}
