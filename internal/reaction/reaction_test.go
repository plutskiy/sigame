package reaction

import (
	"bytes"
	"image"
	"image/color/palette"
	"image/gif"
	"image/png"
	"testing"
)

func tinyGIF(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	frame := image.NewPaletted(image.Rect(0, 0, 4, 4), palette.Plan9)
	if err := gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestStore_AddKeepsGIFAndSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	data := tinyGIF(t)
	r, err := s.Add(data)
	if err != nil {
		t.Fatalf("Add(gif) error = %v", err)
	}
	if !s.Has(Prefix + r.ID) {
		t.Fatal("Has() = false for added reaction")
	}
	_, ct, err := s.File(r.ID)
	if err != nil || ct != "image/gif" {
		t.Fatalf("File() = %q, %v; want image/gif", ct, err)
	}

	// После перезапуска сервера реакция на месте.
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s2.List(); len(got) != 1 || got[0].ID != r.ID {
		t.Fatalf("after reopen List() = %v, want [%s]", got, r.ID)
	}

	if err := s2.Delete(r.ID); err != nil {
		t.Fatal(err)
	}
	if s2.Has(Prefix+r.ID) || len(s2.List()) != 0 {
		t.Fatal("reaction still present after Delete")
	}
}

func TestStore_RejectsNonImagesAndHugeImages(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add([]byte("<svg onload=alert(1)>")); err != ErrNotImage {
		t.Fatalf("Add(svg) error = %v, want ErrNotImage", err)
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, MaxSide+1, 2)))
	if _, err := s.Add(buf.Bytes()); err != ErrTooLarge {
		t.Fatalf("Add(huge png) error = %v, want ErrTooLarge", err)
	}
	if s.Has("😂") || s.Has(Prefix+"../../etc/passwd") {
		t.Fatal("Has() accepted a non-reaction")
	}
}
