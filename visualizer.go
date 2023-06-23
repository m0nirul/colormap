package main

import (
    "image"
    "image/color"
    "image/png"
    "os"
)

// VisualizePalette creates an image image from a slice of hex color codes
func VisualizePalette(hexCodes []string, width int, height int) (*image.RGBA, error) {
    img := image.NewRGBA(image.Rect(0, 0, width*len(hexCodes), height))
    for i, hex := range hexCodes {
        c, err := hexToColor(hex)
        if err != nil {
            return nil, err
        }
        for x := i * width; x < (i+1)*width; x++ {
            for y := 0; y < height; y++ {
                img.Set(x, y, c)
            }
        }
    }
    return img, nil
}

// ExportPalettePNG saves the palette visualization as a PNG file
func ExportPalettePNG(hexCodes []string, width int, height int, filename string) error {
    img, err := VisualizePalette(hexCodes, width, height)
    if err != nil {
        return err
    }
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()
    return png.Encode(file, img)
}

// hexToColor helper converts hex string to color.Color
func hexToColor(hex string) (color.Color, error) {
    var r, g, b uint8
    if len(hex) == 7 && hex[0] == '#' {
        _, err := sscanf(hex[1:], "%02x%02x%02x", &r, &g, &b)
        if err != nil {
            return nil, err
        }
        return color.RGBA{R: r, G: g, B: b, A: 255}, nil
    }
    return nil, ErrInvalidHex
}

var ErrInvalidHex = os.ErrInvalid

// sscanf is a helper to scan hex values since fmt.Sscanf doesn't return values
func sscanf(str, fmt string, a ...interface{}) (int, error) {
    return fmtSscanf(str, fmt, a...)
}

// fmtSscanf delegates to fmt.Sscanf, keeping code readable
import "fmt"
func fmtSscanf(str, fmt string, a ...interface{}) (int, error) {
    return fmt.Sscanf(str, fmt, a...)
}
