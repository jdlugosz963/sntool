package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/jdlugosz963/sntool/parser"
)

// TestImageAgainstOracle renders each page to grayscale and compares it
// pixel-for-pixel with `supernote-tool convert -t png`. Opt-in via
// SNTOOL_SAMPLES; pages the oracle cannot render are skipped.
func TestImageAgainstOracle(t *testing.T) {
	dir := os.Getenv("SNTOOL_SAMPLES")
	if dir == "" {
		t.Skip("set SNTOOL_SAMPLES to a directory of .note files to run")
	}
	if _, err := exec.LookPath("supernote-tool"); err != nil {
		t.Skip("supernote-tool not in PATH")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.note"))
	tmp := t.TempDir()

	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			nb, err := parser.ParseFile(f, parser.Loose)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			for p := range nb.Pages {
				oraclePNG := filepath.Join(tmp, "o.png")
				if err := exec.Command("supernote-tool", "convert", "-n", strconv.Itoa(p), "-t", "png", f, oraclePNG).Run(); err != nil {
					continue // oracle cannot render this page (e.g. 'none' protocol)
				}
				oImg, err := loadGray(oraclePNG)
				if err != nil {
					t.Fatalf("page %d load oracle: %v", p, err)
				}
				aImg, err := Image(nb, p, Options{})
				if err != nil {
					t.Fatalf("page %d render: %v", p, err)
				}
				if oImg.Bounds() != aImg.Bounds() {
					t.Errorf("page %d bounds %v != oracle %v", p, aImg.Bounds(), oImg.Bounds())
					continue
				}
				if maxdiff := grayMaxDiff(oImg, aImg); maxdiff != 0 {
					t.Errorf("page %d max pixel diff = %d, want 0", p, maxdiff)
				}
			}
		})
	}
}

// loadGray decodes a PNG into an *image.Gray.
func loadGray(path string) (*image.Gray, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	g := image.NewGray(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			g.Set(x, y, color.GrayModel.Convert(img.At(x, y)))
		}
	}
	return g, nil
}

func grayMaxDiff(a, b *image.Gray) int {
	max := 0
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		if d < 0 {
			d = -d
		}
		if d > max {
			max = d
		}
	}
	return max
}
