package main

import (
    "image"
    "image/color"
    "image/draw"
)

// GeneratePaletteImage creates an image preview of the color palette.
func GeneratePaletteImage(hexCodes []string, width, height int) (*image.RGBA, error) {
    if len(hexCodes) == 0 {
        return nil, nil
    }

    img := image.NewRGBA(image.Rect(0, 0, width, height))
    n := len(hexCodes)
    swatchWidth := width / n

    for i, hex := range hexCodes {
        col, err := HexToColor(hex)
        if err != nil {
            return nil, err
        }
        r := image.Rect(i*swatchWidth, 0, (i+1)*swatchWidth, height)
        draw.Draw(img, r, &image.Uniform{col}, image.Point{}, draw.Src)
    }
    return img, nil
}
