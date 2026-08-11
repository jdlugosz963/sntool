// Package format holds the low-level constants and block primitives of the
// Supernote .note container. A .note file is a flat sequence of length-prefixed
// blocks: a 4-byte little-endian length followed by that many payload bytes.
// Metadata blocks carry text of the form `<KEY:VALUE><KEY:VALUE>...`; content
// blocks (bitmaps, recognition data) carry raw bytes.
package format

import (
	"encoding/binary"
	"fmt"
	"regexp"
)

// Block framing sizes.
const (
	AddressSize     = 4 // width of an address field (little-endian)
	LengthFieldSize = 4 // width of a block's leading length field
)

// Page pixel dimensions. Standard devices render 1404x1872; the N5 (A5X2)
// renders 1920x2560. The concrete size is chosen from the header's
// APPLY_EQUIPMENT (see notebook).
const (
	PageWidth  = 1404
	PageHeight = 1872

	A5X2PageWidth  = 1920
	A5X2PageHeight = 2560
)

// paramPattern matches one `<KEY:VALUE>` metadata entry. KEY excludes the
// delimiters; VALUE is non-greedy so the first `>` closes the entry.
var paramPattern = regexp.MustCompile(`<([^:<>]+):(.*?)>`)

// Params is a parsed metadata block. A key may legitimately repeat (e.g. PAGE,
// TITLE_*), so every key maps to the ordered list of its values.
type Params map[string][]string

// Get returns the first value for key, or "" if absent.
func (p Params) Get(key string) string {
	if v := p[key]; len(v) > 0 {
		return v[0]
	}
	return ""
}

// All returns every value for key in occurrence order (nil if absent).
func (p Params) All(key string) []string { return p[key] }

// Has reports whether key is present.
func (p Params) Has(key string) bool { _, ok := p[key]; return ok }

// ParseParams extracts all `<KEY:VALUE>` entries from a metadata block's text.
func ParseParams(text string) Params {
	p := Params{}
	for _, m := range paramPattern.FindAllStringSubmatch(text, -1) {
		p[m[1]] = append(p[m[1]], m[2])
	}
	return p
}

// ReadBlock returns the payload of the length-prefixed block at address.
// address 0 is the format's "absent" sentinel and yields (nil, nil).
func ReadBlock(data []byte, address int) ([]byte, error) {
	if address == 0 {
		return nil, nil
	}
	if address < 0 || address+LengthFieldSize > len(data) {
		return nil, fmt.Errorf("block address %d out of range (size %d)", address, len(data))
	}
	n := int(binary.LittleEndian.Uint32(data[address:]))
	start := address + LengthFieldSize
	if start+n > len(data) {
		return nil, fmt.Errorf("block at %d claims %d bytes, past end (size %d)", address, n, len(data))
	}
	return data[start : start+n], nil
}

// ReadParams reads the block at address and parses it as metadata. An address
// of 0 yields an empty (non-nil) Params, matching the format's convention that
// a zero address means "no block".
func ReadParams(data []byte, address int) (Params, error) {
	b, err := ReadBlock(data, address)
	if err != nil {
		return nil, err
	}
	return ParseParams(string(b)), nil
}

// FooterAddress returns the address of the footer block, stored in the file's
// last AddressSize bytes.
func FooterAddress(data []byte) (int, error) {
	if len(data) < AddressSize {
		return 0, fmt.Errorf("file too small (%d bytes) to hold a footer address", len(data))
	}
	return int(binary.LittleEndian.Uint32(data[len(data)-AddressSize:])), nil
}
