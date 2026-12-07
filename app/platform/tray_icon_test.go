package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestBadgedIconPNG(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			source.Set(x, y, color.RGBA{R: 30, G: 120, B: 220, A: 255})
		}
	}
	var raw bytes.Buffer
	if err := png.Encode(&raw, source); err != nil {
		t.Fatal(err)
	}
	badged, err := badgedIconPNG(raw.Bytes())
	if err != nil {
		t.Fatalf("badge: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(badged))
	if err != nil {
		t.Fatal(err)
	}
	// 64×64 图标、半径 16、圆心 (47,47)：中心应为红色角标。
	r, g, b, _ := decoded.At(47, 47).RGBA()
	if r>>8 < 200 || g>>8 > 80 || b>>8 > 80 {
		t.Fatalf("expected red badge at center, got r=%d g=%d b=%d", r>>8, g>>8, b>>8)
	}
	r, g, b, _ = decoded.At(2, 2).RGBA()
	if r>>8 != 30 || g>>8 != 120 || b>>8 != 220 {
		t.Fatalf("top-left pixel changed: %d %d %d", r>>8, g>>8, b>>8)
	}
}

func TestBadgedIconRejectsNonPNG(t *testing.T) {
	if _, err := badgedIconPNG([]byte("not-an-image")); err == nil {
		t.Fatal("expected decode error")
	}
}
