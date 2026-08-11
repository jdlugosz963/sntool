package render

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"strconv"
	"strings"

	"github.com/jdlugosz963/sntool/decoder"
	"github.com/jdlugosz963/sntool/notebook"
	"github.com/jdlugosz963/sntool/trace"
)

// SVG renders page pageIdx to an SVG string: a base64-PNG background image plus
// one traced, filled path per distinct ink shade present.
func SVG(nb *notebook.Notebook, pageIdx int, opts Options) (string, error) {
	if pageIdx < 0 || pageIdx >= len(nb.Pages) {
		return "", fmt.Errorf("page %d out of range (0..%d)", pageIdx, len(nb.Pages)-1)
	}
	page := nb.Pages[pageIdx]
	w, h := nb.Width(), nb.Height()
	if page.Horizontal() {
		w, h = h, w
	}

	// Background: everything but the ink layers, embedded as a PNG image.
	bgImg, err := flattenPage(nb, page, Options{Palette: opts.Palette, include: onlyBG})
	if err != nil {
		return "", err
	}
	bgPNG, err := encodePNG(bgImg)
	if err != nil {
		return "", err
	}

	// Ink: the non-background layers, traced per shade. Geometry always uses the
	// default palette; fills come from it too (custom colors are a later knob).
	inkImg, err := flattenPage(nb, page, Options{Palette: decoder.DefaultPalette, include: exceptBG})
	if err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="utf-8" ?>`+"\n")
	fmt.Fprintf(&b, `<svg baseProfile="full" version="1.1" width="%d" height="%d" `+
		`xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">`+"\n", w, h)
	fmt.Fprintf(&b, `<image x="0" y="0" width="%d" height="%d" xlink:href="data:image/png;base64,%s"/>`+"\n",
		w, h, bgPNG)

	for _, val := range inkShades(inkImg, decoder.DefaultPalette.Transparent) {
		contours, err := trace.Trace(inkImg, func(v byte) bool { return v == val })
		if err != nil {
			return "", err
		}
		if len(contours) == 0 {
			continue
		}
		fmt.Fprintf(&b, `<path fill="%s" d="%s"/>`+"\n", grayWeb(val), pathData(contours))
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}

// minShadeArea is the smallest total pixel count a shade needs to be worth
// tracing. potrace removes speckles of size <= 2 (its default turd size), so a
// shade with fewer pixels can never produce a path; skipping them avoids a
// full-bitmap trace pass per noise value on high-resolution grayscale pages.
const minShadeArea = 3

// inkShades returns the distinct non-transparent pixel values with enough area
// to render, sorted ascending (darkest first). High-resolution grayscale pages
// carry many intermediate levels; each meaningful one becomes its own path.
func inkShades(img *image.Gray, transparent byte) []byte {
	var count [256]int
	for _, v := range img.Pix {
		count[v]++
	}
	var vals []byte
	for v := 0; v < 256; v++ {
		if byte(v) != transparent && count[v] >= minShadeArea {
			vals = append(vals, byte(v))
		}
	}
	return vals
}

// onlyBG selects the background layer.
func onlyBG(name string) bool { return name == "BGLAYER" }

// exceptBG selects every layer but the background.
func exceptBG(name string) bool { return name != "BGLAYER" }

// pathData serializes contours as an SVG path 'd' attribute.
func pathData(contours []trace.Contour) string {
	var b strings.Builder
	for i, c := range contours {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString("M ")
		writePoint(&b, c.Start)
		for _, s := range c.Segments {
			if s.Corner {
				b.WriteString(" L ")
				writePoint(&b, s.C2)
				b.WriteString(" L ")
				writePoint(&b, s.End)
			} else {
				b.WriteString(" C ")
				writePoint(&b, s.C1)
				b.WriteByte(' ')
				writePoint(&b, s.C2)
				b.WriteByte(' ')
				writePoint(&b, s.End)
			}
		}
		b.WriteString(" Z")
	}
	return b.String()
}

func writePoint(b *strings.Builder, p trace.Point) {
	b.WriteString(num(p.X))
	b.WriteByte(' ')
	b.WriteString(num(p.Y))
}

// num formats a coordinate with up to 3 decimals, trimming trailing zeros.
func num(f float64) string {
	return strconv.FormatFloat(f, 'f', 3, 64)
}

// grayWeb renders an 8-bit gray value as a #rrggbb web color.
func grayWeb(v byte) string {
	h := strconv.FormatInt(int64(v), 16)
	if len(h) == 1 {
		h = "0" + h
	}
	return "#" + h + h + h
}

// encodePNG encodes an image to base64 PNG.
func encodePNG(img image.Image) (string, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
