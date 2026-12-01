package main

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestImgToBytesLayout(t *testing.T) {
	previous := disableDithering
	t.Cleanup(func() { disableDithering = previous })

	cases := []struct {
		name   string
		rows   []string
		width  int
		height int
		want   []byte
	}{
		{
			name:  "mirrored columns and most significant bit first",
			rows:  []string{"#..", ".#.", "..#", "#..", "..#", ".#.", "#..", "..#"},
			width: 3, height: 8,
			want: []byte{0x29, 0x44, 0x92},
		},
		{
			name:  "columns share bytes and unused trailing bit stays clear",
			rows:  []string{"#..", ".#.", "..#", "#..", "..#"},
			width: 3, height: 5,
			want: []byte{0x2a, 0x24},
		},
		{
			name:  "nearest neighbor enlargement",
			rows:  []string{"#.", ".#"},
			width: 4, height: 8,
			want: []byte{0x0f, 0x0f, 0xf0, 0xf0},
		},
		{
			name:  "nearest neighbor reduction",
			rows:  []string{"##..", "##..", "..##", "..##"},
			width: 2, height: 2,
			want: []byte{0x60},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			// Nonzero bounds ensure scaling uses the source rectangle, not (0,0).
			source := image.NewRGBA(image.Rect(7, 11, 7+len(test.rows[0]), 11+len(test.rows)))
			for row, pixels := range test.rows {
				for col, pixel := range pixels {
					shade := color.White
					if pixel == '#' {
						shade = color.Black
					}
					source.Set(7+col, 11+row, shade)
				}
			}
			original := bytes.Clone(source.Pix)
			var input image.Image = source
			for _, disabled := range []bool{true, false} {
				disableDithering = disabled
				got := ImgToBytes(test.width, test.height, &input)
				if !bytes.Equal(got, test.want) {
					t.Errorf("disableDithering=%t: got % x, want % x", disabled, got, test.want)
				}
				if !bytes.Equal(source.Pix, original) {
					t.Fatal("conversion mutated the source image")
				}
			}
		})
	}
}
