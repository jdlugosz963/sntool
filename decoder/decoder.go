// Package decoder turns a layer's compressed bitmap block into an 8-bit
// grayscale pixel buffer. Each protocol (RATTA_RLE, SN_ASA_COMPRESS, PNG) has
// its own Decoder; the pixel value 0xff (Transparent) marks "no ink" so layers
// can be composited.
package decoder

// Palette maps the device's four pen shades (plus transparent and the X-series
// compatibility grays) to 8-bit grayscale output values.
type Palette struct {
	Black          byte
	DarkGray       byte
	Gray           byte
	White          byte
	Transparent    byte
	DarkGrayCompat byte
	GrayCompat     byte
}

// DefaultPalette is supernotelib's default grayscale mapping.
var DefaultPalette = Palette{
	Black:          0x00,
	DarkGray:       0x9d,
	Gray:           0xc9,
	White:          0xfe,
	Transparent:    0xff,
	DarkGrayCompat: 0x30,
	GrayCompat:     0x50,
}

// Options tune a single Decode call.
type Options struct {
	Palette    Palette
	AllBlank   bool // background is blank-white: RLE special runs are short
	Horizontal bool // landscape page: width/height are swapped before decoding
}

// Decoder decodes a compressed bitmap into a row-major 8-bit grayscale buffer.
// width and height are the page dimensions; the returned w,h are the buffer's
// dimensions (swapped from the inputs when Options.Horizontal is set).
type Decoder interface {
	Decode(data []byte, width, height int, opts Options) (buf []byte, w, h int, err error)
}

// ForProtocol returns the decoder for a layer protocol. highres selects the
// X2 color codes for RATTA_RLE. It returns nil for an unknown protocol.
func ForProtocol(protocol string, highres bool) Decoder {
	switch protocol {
	case "RATTA_RLE":
		if highres {
			return NewRattaRLEX2()
		}
		return NewRattaRLE()
	case "SN_ASA_COMPRESS":
		return NewFlate()
	default:
		return nil
	}
}
