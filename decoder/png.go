package decoder

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
)

// PNG decodes a plain PNG block, used for custom user background templates
// (PAGESTYLE starting with "user_").
type PNG struct{}

// NewPNG returns a PNG decoder.
func NewPNG() *PNG { return &PNG{} }

// Decode implements Decoder, returning an 8-bit grayscale buffer. The decoded
// image must match the requested page dimensions (orientation-swapped when
// Options.Horizontal is set).
func (PNG) Decode(data []byte, width, height int, opts Options) ([]byte, int, int, error) {
	if opts.Horizontal {
		width, height = height, width
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("PNG: %w", err)
	}
	b := img.Bounds()
	if b.Dx() != width || b.Dy() != height {
		return nil, 0, 0, fmt.Errorf("PNG: size %dx%d, expected %dx%d", b.Dx(), b.Dy(), width, height)
	}
	buf := make([]byte, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			// Rec. 601 luma, inputs are 16-bit; shift back to 8-bit.
			buf[y*width+x] = byte((299*r + 587*g + 114*bl) / 1000 >> 8)
		}
	}
	return buf, width, height, nil
}
