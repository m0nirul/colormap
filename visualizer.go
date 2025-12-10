package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

// VisualizePalette creates an image preview for a slice of colors.
func VisualizePalette(hexColors []string, width int, height int) (image.Image, error) {
	if len(hexColors) == 0 {
		return nil, nil // No colors provided, nothing to visualize
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	cellWidth := width / len(hexColors)

	for i, hex := range hexColors {
		c, err := hexToColor(hex)
		if err != nil {
			return nil, err // Failed to parse color, return detailed error
		}
		fillRect(img, i*cellWidth, 0, cellWidth, height, c)
	}

	return img, nil
}

// ExportPalettePNG saves a palette visualization to a PNG file.
func ExportPalettePNG(filename string, img image.Image) error {
	file, err := os.Create(filename)
	if err != nil {
		return err // Couldn't create file
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		return err // Encoding to PNG failed
	}

	return nil
}

// fillRect fills a rectangle area in an image with a color.
func fillRect(img *image.RGBA, x, y, w, h int, col color.Color) {
	for i := 0; i < w; i++ {
		for j := 0; j < h; j++ {
			img.Set(x+i, y+j, col)
		}
	}
}

// hexToColor converts hex color string to color.Color
func hexToColor(hex string) (color.Color, error) {
	if len(hex) == 7 && hex[0] == '#' {
		var r, g, b uint8
		_, err := sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
		if err != nil {
			return nil, err
		}
		return color.RGBA{r, g, b, 255}, nil
	}
	return nil, &HexParseError{hex}
}

// HexParseError is returned when a hex string cannot be parsed.
type HexParseError struct {
	Hex string
}

func (e *HexParseError) Error() string {
	return "invalid hex color: " + e.Hex
}

// sscanf is a helper for format scanning. This implementation uses fmt.Sscanf.
import "fmt"

func sscanf(str, format string, a ...interface{}) (int, error) {
	return fmt.Sscanf(str, format, a...)
}
