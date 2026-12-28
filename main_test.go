package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRequiresScene(t *testing.T) {
	err := run(nil)
	if err == nil || !strings.Contains(err.Error(), "scene file") {
		t.Fatalf("run() error = %v, want a missing-scene error", err)
	}
}

func TestWritePNG(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "image.png")
	want := color.RGBA64{R: 12345, G: 23456, B: 34567, A: 65535}
	img := image.NewRGBA64(image.Rect(0, 0, 1, 1))
	img.SetRGBA64(0, 0, want)

	if err := writePNG(filename, img); err != nil {
		t.Fatalf("writePNG() error = %v", err)
	}
	file, err := os.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatalf("decode written PNG: %v", err)
	}
	gotR, gotG, gotB, gotA := decoded.At(0, 0).RGBA()
	wantR, wantG, wantB, wantA := want.RGBA()
	if gotR != wantR || gotG != wantG || gotB != wantB || gotA != wantA {
		t.Fatalf("written pixel = (%d, %d, %d, %d), want (%d, %d, %d, %d)",
			gotR, gotG, gotB, gotA, wantR, wantG, wantB, wantA)
	}
}
