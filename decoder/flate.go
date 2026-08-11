package decoder

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
)

// SN_ASA_COMPRESS 16-bit color codes.
const (
	flateBlack      = 0x0000
	flateBackground = 0xffff
	flateDarkGray   = 0x2104
	flateGray       = 0xe1e2
)

// Flate internal (pre-crop) dimensions. The stored bitmap is a 1404x1888 image
// of uint16 codes, rotated 90 clockwise to 1888x1404, then the bottom 16 rows
// are dropped to yield the 1404x1872 page.
const (
	flateInnerWidth  = 1404
	flateInnerHeight = 1888
	flateCropRows    = 16
)

// Flate decodes the SN_ASA_COMPRESS (zlib) protocol.
type Flate struct{}

// NewFlate returns a SN_ASA_COMPRESS decoder.
func NewFlate() *Flate { return &Flate{} }

// Decode implements Decoder. It ignores Options.Horizontal (this protocol is
// used only by fixed-size original-series pages).
func (Flate) Decode(data []byte, width, height int, opts Options) ([]byte, int, int, error) {
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("SN_ASA_COMPRESS: %w", err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("SN_ASA_COMPRESS: %w", err)
	}
	want := flateInnerWidth * flateInnerHeight
	if len(raw) != want*2 {
		return nil, 0, 0, fmt.Errorf("SN_ASA_COMPRESS: got %d bytes, expected %d", len(raw), want*2)
	}

	// src[r][c] as row-major uint16, r in [0,innerWidth), c in [0,innerHeight).
	code := func(r, c int) uint16 {
		return binary.LittleEndian.Uint16(raw[(r*flateInnerHeight+c)*2:])
	}

	palette := opts.Palette
	outH := flateInnerHeight - flateCropRows // 1872
	outW := flateInnerWidth                  // 1404
	buf := make([]byte, outW*outH)
	// Rotate 90 clockwise: dst[i][j] = src[innerWidth-1-j][i]; keep first outH rows.
	for i := 0; i < outH; i++ {
		for j := 0; j < outW; j++ {
			var g byte
			switch code(flateInnerWidth-1-j, i) {
			case flateBlack:
				g = palette.Black
			case flateDarkGray:
				g = palette.DarkGray
			case flateGray:
				g = palette.Gray
			case flateBackground:
				g = palette.White
			default:
				g = palette.White
			}
			buf[i*outW+j] = g
		}
	}
	return buf, outW, outH, nil
}
