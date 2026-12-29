package main

import (
	"image/color"
	"reflect"
	"strings"
	"testing"
)

func TestReadPalette(t *testing.T) {
	want := []color.Color{color.NRGBA{0, 1, 2, 255}, color.NRGBA{255, 254, 253, 255}}
	for _, input := range []string{
		"000102\r\n#FFfeFd\r\n",
		"GIMP Palette\n0 1 2\n255 254 253",
		"GIMP Palette\nName: Example\nColumns: 2\n#\n 0  1\t2 Dark\n\n255 254 253 Light",
	} {
		got, err := readPalette(strings.NewReader(input))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("readPalette(%q) = %v, %v, want %v", input, got, err, want)
		}
	}
}

func TestReadPaletteErrors(t *testing.T) {
	for _, input := range []string{"abc", "000000FF", "aaZZcc", "GIMP Palette\n256 1 2", "GIMP Palette\n0 1", "GIMP Palette\n0 -1 1"} {
		if _, err := readPalette(strings.NewReader(input)); err == nil {
			t.Errorf("readPalette(%q) should fail", input)
		}
	}
}
