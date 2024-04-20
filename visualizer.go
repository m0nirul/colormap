package colormap

import (
    "image"
    "image/color"
    "image/draw"
    "image/png"
    "os"
)

// GeneratePaletteImage creates an image representation of the color palette
func GeneratePaletteImage(palette []string, size int) image.Image {
    l := len(palette)
    width := size * l
    height := size
    img := image.NewRGBA(image.Rect(0, 0, width, height))

    for i, hex := range palette {
        rgb, err := hexToRGBA(hex)
        if err != nil {
            rgb = color.RGBA{200, 200, 200, 255} // fallback color
        }
        rect := image.Rect(i*size, 0, (i+1)*size, height)
        draw.Draw(img, rect, &image.Uniform{rgb}, image.Point{}, draw.Src)
    }
    return img
}

// ExportPalettePNG exports the palette image as a PNG file
func ExportPalettePNG(palette []string, size int, filename string) error {
    img := GeneratePaletteImage(palette, size)
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()
    return png.Encode(file, img)
}

func hexToRGBA(hex string) (color.RGBA, error) {
    // Accepts #RRGGBB or RRGGBB
    var r, g, b uint8
    hex = trimHexPrefix(hex)
    if len(hex) != 6 {
        return color.RGBA{}, ErrInvalidHex
    }
    _, err := fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
    return color.RGBA{r, g, b, 255}, err
}

func trimHexPrefix(s string) string {
    if len(s) > 0 && s[0] == '#' {
        return s[1:]
    }
    return s
}

var ErrInvalidHex = fmt.Errorf("invalid hex color code")
