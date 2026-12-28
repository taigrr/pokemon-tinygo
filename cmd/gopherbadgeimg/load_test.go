package main

import (
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/bmp"
)

func TestLoadImgFormats(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for row := range 2 {
		for col := range 3 {
			source.Set(col, row, color.White)
		}
	}
	source.Set(1, 1, color.Black)
	tests := []struct {
		name     string
		encode   func(io.Writer, image.Image) error
		lossless bool
	}{
		{"png", png.Encode, true},
		{"bmp", bmp.Encode, true},
		{"jpeg", func(out io.Writer, img image.Image) error { return jpeg.Encode(out, img, nil) }, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Deliberately omit an extension: detection must use the image contents.
			filename := filepath.Join(t.TempDir(), "image")
			output, err := os.Create(filename)
			if err != nil {
				t.Fatal(err)
			}
			encodeErr := test.encode(output, source)
			closeErr := output.Close()
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			loaded, err := LoadImg(filename)
			if err != nil {
				t.Fatal(err)
			}
			if loaded == nil || *loaded == nil {
				t.Fatal("LoadImg returned a nil image")
			}
			if (*loaded).Bounds() != source.Bounds() {
				t.Fatalf("bounds = %v, want %v", (*loaded).Bounds(), source.Bounds())
			}
			if test.lossless {
				for row := range 2 {
					for col := range 3 {
						got := color.NRGBAModel.Convert((*loaded).At(col, row))
						want := color.NRGBAModel.Convert(source.At(col, row))
						if got != want {
							t.Errorf("pixel (%d, %d) = %v, want %v", col, row, got, want)
						}
					}
				}
			}
		})
	}
}

func TestLoadImgErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		loaded, err := LoadImg(filepath.Join(t.TempDir(), "missing.png"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("error = %v, want file-not-found", err)
		}
		if loaded != nil {
			t.Fatal("expected nil image on error")
		}
	})
	for _, test := range []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"unsupported", []byte("not an image")},
		{"truncated png", []byte("\x89PNG\r\n\x1a\n")},
	} {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "bad.png")
			if err := os.WriteFile(filename, test.data, 0o600); err != nil {
				t.Fatal(err)
			}
			loaded, err := LoadImg(filename)
			if err == nil {
				t.Fatal("expected decoding error")
			}
			if loaded != nil {
				t.Fatal("expected nil image on error")
			}
		})
	}
}
