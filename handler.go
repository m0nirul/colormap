package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
)

// Renders the homepage with a simple input form.
func renderHome(w http.ResponseWriter, r *http.Request) {
	html := `
	<html>
	<head><title>colormap preview</title></head>
	<body>
	<h2>Enter hex color codes (space separated):</h2>
	<form method="POST" action="/preview">
		<input type="text" name="hexes" style="width:80%;" />
		<button type="submit">Preview</button>
	</form>
	</body></html>`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

// Handles palette preview. Returns visualization as HTML.
func previewPalette(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}
	hexStr := r.FormValue("hexes")
	colors, err := parseHexCodes(hexStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var b strings.Builder
	b.WriteString(`<html><body><h3>Palette Preview</h3><div style='display:flex;'>`)
	for _, c := range colors {
		b.WriteString(fmt.Sprintf("<div style='background:%s;width:60px;height:60px;line-height:60px;text-align:center;margin:5px;border-radius:8px;color:#333;font-weight:bold'>%s</div>", c, c))
	}
	b.WriteString(`</div><br><form method='POST' action='/export'><input type='hidden' name='hexes' value='` + htmlEscape(hexStr) + `'/><button type='submit'>Export as PNG</button></form><br><a href='/'>Back</a></body></html>`)
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, b.String())
}

// Handles PNG export of the palette visualization.
func exportPNG(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}
	hexStr := r.FormValue("hexes")
	colors, err := parseHexCodes(hexStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	const (
		widthPer = 80
		height = 100
		margin = 10
	)
	imgWidth := len(colors)*widthPer + (len(colors)-1)*margin
	img := image.NewRGBA(image.Rect(0, 0, imgWidth, height))
	for i, hex := range colors {
		x := i*(widthPer+margin)
		fillRect(img, x, 0, widthPer, height, parseHexColor(hex))
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", "attachment; filename=palette.png")
	png.Encode(w, img)
}

// Fills a rectangle within an RGBA image.
func fillRect(img *image.RGBA, x, y, w, h int, clr color.Color) {
	for i := x; i < x+w; i++ {
		for j := y; j < y+h; j++ {
			img.Set(i, j, clr)
		}
	}
}

// Converts hex code to color.Color. Expects #RRGGBB.
func parseHexColor(s string) color.Color {
	var r, g, b uint8
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return color.RGBA{r, g, b, 255}
}

// Simple HTML escaping (for hidden fields).
func htmlEscape(s string) string {
	js, _ := json.Marshal(s)
	if len(js) > 2 {
		return string(js[1 : len(js)-1])
	}
	return s
}
