package render

import (
	"encoding/xml"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/jdlugosz963/sntool/notebook"
	"github.com/jdlugosz963/sntool/parser"
)

type svgDoc struct {
	XMLName xml.Name `xml:"svg"`
	Width   int      `xml:"width,attr"`
	Height  int      `xml:"height,attr"`
	Images  []struct {
		Href string `xml:"href,attr"`
	} `xml:"image"`
	Paths []struct {
		Fill string `xml:"fill,attr"`
		D    string `xml:"d,attr"`
	} `xml:"path"`
}

// TestSVGStructure renders each page to SVG and checks it is well-formed, sized
// to the page, and carries exactly one background image. Opt-in via
// SNTOOL_SAMPLES. When rsvg-convert is present, it also rasterizes the SVG and
// asserts the traced ink overlaps the raster render (correct, non-flipped).
func TestSVGStructure(t *testing.T) {
	dir := os.Getenv("SNTOOL_SAMPLES")
	if dir == "" {
		t.Skip("set SNTOOL_SAMPLES to a directory of .note files to run")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.note"))
	rsvg, _ := exec.LookPath("rsvg-convert")
	tmp := t.TempDir()

	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			nb, err := parser.ParseFile(f, parser.Loose)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			for p := range nb.Pages {
				svg, err := SVG(nb, p, Options{})
				if err != nil {
					t.Fatalf("page %d: %v", p, err)
				}
				var doc svgDoc
				if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
					t.Fatalf("page %d: malformed SVG: %v", p, err)
				}
				w, h := nb.Width(), nb.Height()
				if nb.Pages[p].Horizontal() {
					w, h = h, w
				}
				if doc.Width != w || doc.Height != h {
					t.Errorf("page %d size %dx%d, want %dx%d", p, doc.Width, doc.Height, w, h)
				}
				if len(doc.Images) != 1 {
					t.Errorf("page %d: %d <image>, want 1", p, len(doc.Images))
				}
				if rsvg == "" {
					continue
				}
				checkRaster(t, rsvg, tmp, svg, nb, p, w, h)
			}
		})
	}
}

// checkRaster rasterizes the SVG and asserts its ink overlaps the direct render
// and is not vertically flipped.
func checkRaster(t *testing.T, rsvg, tmp, svg string, nb *notebook.Notebook, page, w, h int) {
	t.Helper()
	svgPath := filepath.Join(tmp, "p.svg")
	pngPath := filepath.Join(tmp, "p.png")
	if err := os.WriteFile(svgPath, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command(rsvg, "-w", strconv.Itoa(w), "-h", strconv.Itoa(h), svgPath, "-o", pngPath).Run(); err != nil {
		t.Fatalf("rsvg-convert: %v", err)
	}
	raster, err := loadGray(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	direct, err := Image(nb, page, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !hasInk(direct) {
		return // blank page: nothing to overlap or orient
	}
	up := iou(raster, direct, false)
	flip := iou(raster, direct, true)
	if up < 0.5 {
		t.Errorf("page %d: SVG/raster ink IoU %.3f too low", page, up)
	}
	if flip >= up {
		t.Errorf("page %d: flipped IoU %.3f >= upright %.3f (orientation wrong)", page, flip, up)
	}
}

// hasInk reports whether any pixel is darker than near-white.
func hasInk(g *image.Gray) bool {
	for _, v := range g.Pix {
		if v < 250 {
			return true
		}
	}
	return false
}

// iou is the intersection-over-union of the "has ink" (value < 250) masks of two
// same-size grayscale images; b may be compared vertically flipped.
func iou(a, b *image.Gray, flipB bool) float64 {
	if a.Bounds() != b.Bounds() {
		return 0
	}
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	var inter, union int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ai := a.GrayAt(x, y).Y < 250
			by := y
			if flipB {
				by = h - 1 - y
			}
			bi := b.GrayAt(x, by).Y < 250
			if ai || bi {
				union++
				if ai && bi {
					inter++
				}
			}
		}
	}
	if union == 0 {
		return 1
	}
	return float64(inter) / float64(union)
}
