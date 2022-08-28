package main

import (
    "fmt"
    "os"
)

func main() {
    // For demonstration: preview a palette of hex colors
    hexCodes := []string{"#FF5733", "#33FF57", "#3357FF"}
    width, height := 300, 100
    img, err := GeneratePaletteImage(hexCodes, width, height)
    if err != nil {
        fmt.Println("Error generating palette image:", err)
        os.Exit(1)
    }
    fmt.Println("Palette image generated successfully.")
    // Export logic will be handled separately
}
