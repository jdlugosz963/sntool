// Package render converts notebook pages to raster images and vector SVG. It
// decodes each layer's bitmap (decoder package), composites the visible layers,
// and — for SVG — traces the result to paths (trace package).
package render

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/jdlugosz963/sntool/decoder"
	"github.com/jdlugosz963/sntool/notebook"
)

// specialWhiteBlockSize is the byte size of a blank-white background block; it
// triggers the RLE all-blank shortcut.
const specialWhiteBlockSize = 0x140e

// Options control rendering.
type Options struct {
	// Palette maps pen shades to grayscale values (zero value uses the default).
	Palette decoder.Palette
	// include, when non-nil, selects which layer names to composite (by
	// effective name); nil means all. Used internally for BG/ink separation.
	include func(name string) bool
}

func (o Options) palette() decoder.Palette {
	if o.Palette == (decoder.Palette{}) {
		return decoder.DefaultPalette
	}
	return o.Palette
}

// Image renders page pageIdx of nb to a flattened grayscale image.
func Image(nb *notebook.Notebook, pageIdx int, opts Options) (*image.Gray, error) {
	if pageIdx < 0 || pageIdx >= len(nb.Pages) {
		return nil, fmt.Errorf("page %d out of range (0..%d)", pageIdx, len(nb.Pages)-1)
	}
	return flattenPage(nb, nb.Pages[pageIdx], opts)
}

// flattenPage composites a page's visible layers into a grayscale image.
func flattenPage(nb *notebook.Notebook, page *notebook.Page, opts Options) (*image.Gray, error) {
	palette := opts.palette()
	w, h := nb.Width(), nb.Height()
	if page.Horizontal() {
		w, h = h, w
	}
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff // white base (RGB_TRANSPARENT)
	}

	// Non-layered (ASA) page: a single whole-page bitmap.
	if !page.IsLayered() {
		if page.Content == nil {
			return img, nil
		}
		dec := decoder.ForProtocol(page.Protocol(), nb.SupportsHighresGrayscale())
		if dec == nil {
			return nil, fmt.Errorf("unknown protocol %q", page.Protocol())
		}
		buf, bw, bh, err := dec.Decode(page.Content, nb.Width(), nb.Height(),
			decoder.Options{Palette: palette, Horizontal: page.Horizontal()})
		if err != nil {
			return nil, err
		}
		if bw != w || bh != h {
			return nil, fmt.Errorf("decoded size %dx%d != page %dx%d", bw, bh, w, h)
		}
		copy(img.Pix, buf)
		return img, nil
	}

	names := effectiveNames(page)
	vis := layerVisibility(page, names)
	order := page.LayerOrder()
	// Composite bottom-to-top: reverse of LAYERSEQ (which is top-to-bottom).
	for i := len(order) - 1; i >= 0; i-- {
		name := order[i]
		if opts.include != nil && !opts.include(name) {
			continue
		}
		if !vis[name] {
			continue
		}
		layer := layerByEffectiveName(page, names, name)
		if layer == nil || layer.Content == nil {
			continue
		}
		buf, bw, bh, err := decodeLayer(nb, page, layer, name, palette)
		if err != nil {
			return nil, fmt.Errorf("layer %s: %w", name, err)
		}
		if bw != w || bh != h {
			return nil, fmt.Errorf("layer %s decoded %dx%d != page %dx%d", name, bw, bh, w, h)
		}
		compositeInto(img.Pix, buf, name == "BGLAYER", palette.Transparent)
	}
	return img, nil
}

// compositeInto overlays src onto dst. Non-transparent src pixels replace dst.
// The background layer is opaque: its transparent pixels become white.
func compositeInto(dst, src []byte, isBackground bool, transparent byte) {
	for i, v := range src {
		switch {
		case v != transparent:
			dst[i] = v
		case isBackground:
			dst[i] = 0xff
		}
	}
}

// decodeLayer decodes one layer's bitmap. The background always uses the
// default palette; custom user-template backgrounds are plain PNG.
func decodeLayer(nb *notebook.Notebook, page *notebook.Page, layer *notebook.Layer, name string, palette decoder.Palette) ([]byte, int, int, error) {
	plt := palette
	if name == "BGLAYER" {
		plt = decoder.DefaultPalette
	}
	style := page.Style()
	allBlank := name == "BGLAYER" && style == "style_white" && len(layer.Content) == specialWhiteBlockSize
	customBG := name == "BGLAYER" && strings.HasPrefix(style, "user_")

	var dec decoder.Decoder
	if customBG {
		dec = decoder.NewPNG()
	} else {
		dec = decoder.ForProtocol(layer.Protocol(), nb.SupportsHighresGrayscale())
	}
	if dec == nil {
		return nil, 0, 0, fmt.Errorf("unknown protocol %q", layer.Protocol())
	}
	return dec.Decode(layer.Content, nb.Width(), nb.Height(), decoder.Options{
		Palette: plt, AllBlank: allBlank, Horizontal: page.Horizontal(),
	})
}

// effectiveNames returns the composition name of each of the five layer slots,
// applying the workaround for a duplicated MAINLAYER (the second is the BG).
func effectiveNames(page *notebook.Page) []string {
	names := make([]string, len(page.Layers))
	mainSeen := false
	for i, l := range page.Layers {
		n := l.Name()
		if n == "MAINLAYER" {
			if mainSeen {
				n = "BGLAYER"
			} else {
				mainSeen = true
			}
		}
		names[i] = n
	}
	return names
}

// layerByEffectiveName returns the layer whose effective name matches.
func layerByEffectiveName(page *notebook.Page, names []string, name string) *notebook.Layer {
	for i, n := range names {
		if n == name {
			return page.Layers[i]
		}
	}
	return nil
}

// layerInfoEntry is one element of a page's LAYERINFO visibility array.
type layerInfoEntry struct {
	LayerID           *int `json:"layerId"`
	IsBackgroundLayer bool `json:"isBackgroundLayer"`
	IsVisible         bool `json:"isVisible"`
}

// layerVisibility resolves each layer's visibility from LAYERINFO, falling back
// to the MARK-type heuristic for files that lack it.
func layerVisibility(page *notebook.Page, names []string) map[string]bool {
	info := page.LayerInfo()
	if info == "" {
		return markVisibility(page, names)
	}
	var arr []layerInfoEntry
	if json.Unmarshal([]byte(info), &arr) != nil {
		if dec, err := base64.StdEncoding.DecodeString(info); err != nil || json.Unmarshal(dec, &arr) != nil {
			return markVisibility(page, names)
		}
	}
	vis := map[string]bool{}
	for _, e := range arr {
		switch {
		case e.IsBackgroundLayer:
			vis["BGLAYER"] = e.IsVisible
		case e.LayerID != nil && *e.LayerID == 0:
			vis["MAINLAYER"] = e.IsVisible
		case e.LayerID != nil:
			vis["LAYER"+strconv.Itoa(*e.LayerID)] = e.IsVisible
		}
	}
	if _, ok := vis["MAINLAYER"]; !ok {
		vis["MAINLAYER"] = true // some old files omit it
	}
	return vis
}

// markVisibility makes only MARK-type layers visible (used for mark files).
func markVisibility(page *notebook.Page, names []string) map[string]bool {
	vis := map[string]bool{}
	for i, l := range page.Layers {
		vis[names[i]] = l.Type() == "MARK"
	}
	return vis
}
