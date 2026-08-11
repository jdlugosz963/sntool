# sntool

Native-Go library and CLI for Ratta Supernote `.note` files: parse metadata and
convert pages to raster (PNG) or vector (SVG). A clean-room reimplementation of
the parts of `supernotelib` that matter for analysis and vectorization.

## Library

```go
nb, err := sntool.Open("note.note")     // *notebook.Notebook
view := nb.View()                       // JSON-serializable metadata

img, err := render.Image(nb, 0, render.Options{}) // *image.Gray (flattened)
svg, err := render.SVG(nb, 0, render.Options{})    // string
```

Packages: `format` (binary block primitives), `parser` (block-tree walk, X- and
ASA-series), `notebook` (domain model + JSON view), `decoder` (RATTA_RLE incl.
X2 high-res, SN_ASA_COMPRESS, PNG), `render` (image + SVG), `trace` (potrace
vectorization via the pure-Go `gotranspile/gotrace`).

## CLI

```
sntool analyze <file.note>                       # metadata as JSON
sntool convert -t png -n 0 <file.note>           # one page to PNG
sntool convert -t svg -a -o page.svg <file.note> # every page to SVG (page_0.svg, …)
```

`-n` is 0-based; `-a` renders all pages, suffixing the output basename with the
page index.

## How conversion works

A `.note` stores each page layer as a *rasterized* bitmap, not stroke vectors.
`render.Image` decodes and composites the visible layers. `render.SVG` embeds the
background as a PNG `<image>`, then traces the ink: for each distinct pen shade it
builds a mask and vectorizes it with potrace into one filled `<path>`. High-res
grayscale pages carry many shade levels, so they yield more paths than the four
classic pen shades.

## Build & test

Pure Go — `go build ./...` needs no system libraries (potrace is vendored via the
`gotranspile/gotrace` port).

```
go build ./...
go test ./...                       # unit tests
SNTOOL_SAMPLES=/path/to/notes go test ./...   # + cross-checks vs supernote-tool
                                              #   and rsvg-convert, when present
```
