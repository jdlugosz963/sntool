package decoder

import "fmt"

// RATTA_RLE color codes (X-series).
const (
	codeBlack           = 0x61
	codeBackground      = 0x62
	codeDarkGray        = 0x63
	codeGray            = 0x64
	codeWhite           = 0x65
	codeMarkerBlack     = 0x66
	codeMarkerDarkGray  = 0x67
	codeMarkerGray      = 0x68
	specialLengthMarker = 0xff
	specialLength       = 0x4000
	specialLengthBlank  = 0x400
)

// X2 (high-resolution grayscale) color codes.
const (
	codeX2DarkGray       = 0x9d
	codeX2Gray           = 0xc9
	codeX2MarkerDarkGray = 0x9e
	codeX2MarkerGray     = 0xca
	codeX2DarkGrayCompat = 0x63
	codeX2GrayCompat     = 0x64
)

// RattaRLE decodes the RATTA_RLE run-length format. codeToGray maps a color
// code to a grayscale value; when fallbackToCode is set, an unmapped code is
// emitted as its own byte value (X2 behavior).
type RattaRLE struct {
	fallbackToCode bool
}

// NewRattaRLE returns a decoder for the X-series RATTA_RLE color codes.
func NewRattaRLE() *RattaRLE { return &RattaRLE{} }

// NewRattaRLEX2 returns a decoder for the X2 high-resolution grayscale codes.
func NewRattaRLEX2() *RattaRLE { return &RattaRLE{fallbackToCode: true} }

// gray maps a color code to a grayscale value for the given palette.
func (d *RattaRLE) gray(code byte, p Palette) byte {
	switch code {
	case codeBlack, codeMarkerBlack:
		return p.Black
	case codeBackground:
		return p.Transparent
	case codeWhite:
		return p.White
	}
	if d.fallbackToCode {
		// X2 codes; 0x63/0x64 keep their X-series compat meaning.
		switch code {
		case codeX2DarkGray, codeX2MarkerDarkGray:
			return p.DarkGray
		case codeX2Gray, codeX2MarkerGray:
			return p.Gray
		case codeX2DarkGrayCompat: // 0x63
			return p.DarkGrayCompat
		case codeX2GrayCompat: // 0x64
			return p.GrayCompat
		default:
			return code // unmapped code used directly as a gray value
		}
	}
	switch code {
	case codeDarkGray, codeMarkerDarkGray:
		return p.DarkGray
	case codeGray, codeMarkerGray:
		return p.Gray
	default:
		return code
	}
}

// Decode implements Decoder.
func (d *RattaRLE) Decode(data []byte, width, height int, opts Options) ([]byte, int, int, error) {
	palette := opts.Palette
	if opts.Horizontal {
		width, height = height, width
	}
	expected := width * height

	buf := make([]byte, 0, expected)
	emit := func(code byte, length int) {
		g := d.gray(code, palette)
		for i := 0; i < length; i++ {
			buf = append(buf, g)
		}
	}

	var holdCode byte
	var holdLen int
	held := false

	i := 0
	for i+1 < len(data) {
		code := data[i]
		length := int(data[i+1])
		i += 2
		pushed := false

		if held {
			held = false
			if code == holdCode {
				// merge the held high run with this continuation
				length = 1 + length + (((holdLen & 0x7f) + 1) << 7)
				emit(code, length)
				pushed = true
			} else {
				// flush the held run at its full high length, then fall
				// through to process the current (code,length) pair
				emit(holdCode, ((holdLen&0x7f)+1)<<7)
			}
		}

		if !pushed {
			switch {
			case length == specialLengthMarker:
				if opts.AllBlank {
					length = specialLengthBlank
				} else {
					length = specialLength
				}
				emit(code, length)
			case length&0x80 != 0:
				holdCode, holdLen, held = code, length, true // resolved next pair
			default:
				emit(code, length+1)
			}
		}
	}

	// A run held at end-of-stream is flushed with a length clamped to fit.
	if held {
		if l := adjustTailLength(holdLen, len(buf), expected); l > 0 {
			emit(holdCode, l)
		}
	}

	if len(buf) != expected {
		return nil, 0, 0, fmt.Errorf("RATTA_RLE: decoded %d bytes, expected %d", len(buf), expected)
	}
	return buf, width, height, nil
}

// adjustTailLength picks the largest power-of-two-scaled run length that still
// fits in the remaining space, for a run terminated by end-of-stream.
func adjustTailLength(tailLength, current, total int) int {
	gap := total - current
	for shift := 7; shift >= 0; shift-- {
		l := ((tailLength & 0x7f) + 1) << shift
		if l <= gap {
			return l
		}
	}
	return 0
}
