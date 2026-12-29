package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"image/color"
	"io"
	"strconv"
	"strings"
)

// readPalette accepts GIMP palettes or one six-digit hex color per line.
// Preserve the order because --recolor maps colors by index.
func readPalette(r io.Reader) ([]color.Color, error) {
	scanner := bufio.NewScanner(r)
	var colors []color.Color
	var gimp bool
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if line == 1 && text == "GIMP Palette" {
			gimp = true
			continue
		}
		if text == "" {
			continue
		}
		if gimp {
			if strings.HasPrefix(text, "#") || (line == 2 && strings.HasPrefix(text, "Name:")) || (line == 3 && strings.HasPrefix(text, "Columns:")) {
				continue
			}
			fields := strings.Fields(text)
			if len(fields) < 3 {
				return nil, fmt.Errorf("line %d: expected three RGB components", line)
			}
			var rgb [3]uint8
			for i := range rgb {
				n, err := strconv.ParseUint(fields[i], 10, 8)
				if err != nil {
					return nil, fmt.Errorf("line %d: invalid RGB component %q", line, fields[i])
				}
				rgb[i] = uint8(n)
			}
			colors = append(colors, color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255})
		} else {
			rgb, err := hex.DecodeString(strings.TrimPrefix(text, "#"))
			if err != nil || len(rgb) != 3 {
				return nil, fmt.Errorf("line %d: expected a six-digit hex color", line)
			}
			colors = append(colors, color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255})
		}
	}
	return colors, scanner.Err()
}
