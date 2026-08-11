// Package sntool is a native-Go library for Ratta Supernote .note files: it
// parses the container, extracts metadata, and renders pages to raster (PNG) or
// vector (SVG). Subpackages: format (binary primitives), parser (block-tree
// walk), notebook (domain model), decoder (bitmap codecs), render (image/SVG),
// trace (potrace vectorization).
package sntool

import (
	"github.com/jdlugosz963/sntool/notebook"
	"github.com/jdlugosz963/sntool/parser"
)

// Open parses the .note file at path with the strict signature policy.
func Open(path string) (*notebook.Notebook, error) {
	return parser.ParseFile(path, parser.Strict)
}
