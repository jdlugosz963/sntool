// Package notebook is the device-agnostic domain model of a parsed Supernote
// note: its metadata, pages, layers and the title/keyword/link annotations.
// The parser package produces a *Notebook; render consumes one. Nothing here
// touches the on-disk binary layout (that lives in format and parser).
package notebook

import (
	"encoding/base64"
	"path"
	"strconv"
	"strings"

	"github.com/jdlugosz963/sntool/format"
)

// Page orientation values as stored in ORIENTATION.
const (
	OrientationVertical   = "1000"
	OrientationHorizontal = "1090"
)

// Recognition status of a page (RECOGNSTATUS).
const (
	RecognNone    = 0
	RecognDone    = 1
	RecognRunning = 2
)

// LayerNames is the fixed slot order of an X-series page's five layer blocks.
var LayerNames = [5]string{"MAINLAYER", "LAYER1", "LAYER2", "LAYER3", "BGLAYER"}

// Rect is an axis-aligned rectangle in page pixel space.
type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// Notebook is a whole parsed .note file.
type Notebook struct {
	Type      string // FILE_TYPE payload marker, e.g. "note"
	Signature string // __signature__, e.g. "SN_FILE_VER_20230015"
	Header    format.Params
	Footer    format.Params
	Pages     []*Page
	Keywords  []*Keyword
	Titles    []*Title
	Links     []*Link
	Cover     []byte
}

// FileID returns the stable file identifier (FILE_ID).
func (n *Notebook) FileID() string { return n.Header.Get("FILE_ID") }

// Device returns the originating equipment tag (APPLY_EQUIPMENT), e.g. "N5".
func (n *Notebook) Device() string { return n.Header.Get("APPLY_EQUIPMENT") }

// Width returns the page width in pixels for this notebook's device.
func (n *Notebook) Width() int {
	if n.Device() == "N5" {
		return format.A5X2PageWidth
	}
	return format.PageWidth
}

// Height returns the page height in pixels for this notebook's device.
func (n *Notebook) Height() int {
	if n.Device() == "N5" {
		return format.A5X2PageHeight
	}
	return format.PageHeight
}

// RealtimeRecognition reports whether the note has realtime handwriting
// recognition enabled (FILE_RECOGN_TYPE == "1").
func (n *Notebook) RealtimeRecognition() bool {
	return n.Header.Get("FILE_RECOGN_TYPE") == "1"
}

// SupportsHighresGrayscale reports whether the signature is new enough to use
// the X2 high-resolution grayscale color codes (>= SN_FILE_VER_20230015).
func (n *Notebook) SupportsHighresGrayscale() bool {
	s := n.Signature
	if len(s) < 8 {
		return false
	}
	v, err := strconv.Atoi(s[len(s)-8:])
	return err == nil && v >= 20230015
}

// Page is one page of a note in placement order.
type Page struct {
	Index      int // 0-based position
	Metadata   format.Params
	Content    []byte   // whole-page bitmap for non-layered (ASA) pages
	Layers     []*Layer // five layer slots for X-series pages (nil-content slots allowed)
	TotalPath  []byte   // raw stroke-path block (not decoded in v1)
	RecognFile []byte
	RecognText []byte
}

// PageID returns the page's stable identity (PAGEID).
func (p *Page) PageID() string { return p.Metadata.Get("PAGEID") }

// Starred reports whether the page is flagged as a favorite (FIVESTAR present
// and non-zero).
func (p *Page) Starred() bool {
	v := p.Metadata.Get("FIVESTAR")
	return v != "" && v != "0"
}

// Style returns the page background style id (PAGESTYLE).
func (p *Page) Style() string { return p.Metadata.Get("PAGESTYLE") }

// Orientation returns the page orientation, defaulting to vertical.
func (p *Page) Orientation() string {
	if o := p.Metadata.Get("ORIENTATION"); o != "" {
		return o
	}
	return OrientationVertical
}

// Horizontal reports whether the page is in landscape orientation.
func (p *Page) Horizontal() bool { return p.Orientation() == OrientationHorizontal }

// RecognStatus returns the recognition status code (RECOGNSTATUS).
func (p *Page) RecognStatus() int {
	v, _ := strconv.Atoi(p.Metadata.Get("RECOGNSTATUS"))
	return v
}

// IsLayered reports whether the page carries the X-series five-layer structure.
func (p *Page) IsLayered() bool { return len(p.Layers) > 0 }

// Protocol returns the bitmap encoding protocol for the page. Layered pages
// take it from the main layer; flat pages from the page's own PROTOCOL.
func (p *Page) Protocol() string {
	if p.IsLayered() {
		return p.Layers[0].Protocol()
	}
	return p.Metadata.Get("PROTOCOL")
}

// LayerOrder returns the top-to-bottom composition order (LAYERSEQ).
func (p *Page) LayerOrder() []string {
	seq := p.Metadata.Get("LAYERSEQ")
	if seq == "" {
		return nil
	}
	return strings.Split(seq, ",")
}

// LayerInfo returns the per-layer visibility JSON (LAYERINFO) with the device's
// '#' key delimiter restored to ':', or "" when absent.
func (p *Page) LayerInfo() string {
	info := p.Metadata.Get("LAYERINFO")
	if info == "" || info == "none" {
		return ""
	}
	return strings.ReplaceAll(info, "#", ":")
}

// Layer is one drawing layer of a page.
type Layer struct {
	Metadata format.Params
	Content  []byte
}

// Name returns the layer's name (LAYERNAME), e.g. "MAINLAYER", "BGLAYER".
func (l *Layer) Name() string { return l.Metadata.Get("LAYERNAME") }

// Protocol returns the layer's bitmap encoding protocol (LAYERPROTOCOL).
func (l *Layer) Protocol() string { return l.Metadata.Get("LAYERPROTOCOL") }

// Type returns the layer type (LAYERTYPE), e.g. "NOTE", "MARK".
func (l *Layer) Type() string { return l.Metadata.Get("LAYERTYPE") }

// Annotation is the shared body of titles/keywords/links: a metadata block,
// optional bitmap content, and the page it belongs to (derived from the footer
// key, not the record body).
type Annotation struct {
	Metadata   format.Params
	Content    []byte
	PageNumber int // 0-based
}

// Title is a handwritten title region on a page.
type Title struct{ Annotation }

// Rect returns the title's bounding rectangle (TITLERECT).
func (t *Title) Rect() (Rect, bool) { return parseRectCSV(t.Metadata.Get("TITLERECT")) }

// Level returns the outline level (TITLELEVEL).
func (t *Title) Level() int { v, _ := strconv.Atoi(t.Metadata.Get("TITLELEVEL")); return v }

// Seq returns the title sequence number (TITLESEQNO).
func (t *Title) Seq() int { v, _ := strconv.Atoi(t.Metadata.Get("TITLESEQNO")); return v }

// Keyword is invisible page-level metadata: decoded text with no visible region.
type Keyword struct{ Annotation }

// Text returns the decoded keyword text (KEYWORD).
func (k *Keyword) Text() string { return k.Metadata.Get("KEYWORD") }

// LinkKind classifies a link's destination, decoded from the footer LINKTYPE.
// Only note/file/web are known device values (the device writes 0 for a link to
// a note page and 1 for a link to a whole note); any other int is unknown but its
// numeric value is preserved (String reports "unknown"). An absent/unparsable
// LINKTYPE is LinkUnknown.
type LinkKind int

const (
	LinkUnknown   LinkKind = -1 // absent/unparsable LINKTYPE (never written by the device)
	LinkNote      LinkKind = 0  // a page of a .note (internal jump when target == own FileID)
	LinkNoteWhole LinkKind = 1  // a whole .note: LINKFILEID set, PAGEID is "none"
	LinkFile      LinkKind = 2  // non-note document on device (pdf, epub, …)
	LinkWeb       LinkKind = 4  // web URL (http/https)
)

// IsNote reports whether the link targets a .note, a page of it or the whole note.
func (k LinkKind) IsNote() bool { return k == LinkNote || k == LinkNoteWhole }

// String returns the kind's stable label ("note"/"file"/"web"/"unknown"); both
// note variants are "note" (a whole-note link just has no target page).
func (k LinkKind) String() string {
	switch {
	case k.IsNote():
		return "note"
	case k == LinkFile:
		return "file"
	case k == LinkWeb:
		return "web"
	default:
		return "unknown"
	}
}

// Link is a tap-target region pointing at another page, note, document or URL.
type Link struct{ Annotation }

// Rect returns the link's bounding rectangle (LINKRECT).
func (l *Link) Rect() (Rect, bool) { return parseRectCSV(l.Metadata.Get("LINKRECT")) }

// Kind classifies the link's destination (LINKTYPE). Unrecognised ints are kept
// as-is (comparing unequal to the known constants) rather than clamped; an
// absent/unparsable one is LinkUnknown, never mistaken for the note value 0.
func (l *Link) Kind() LinkKind {
	v, err := strconv.Atoi(l.Metadata.Get("LINKTYPE"))
	if err != nil {
		return LinkUnknown
	}
	return LinkKind(v)
}

// TargetPageID returns the destination page id (PAGEID), stable across reorder.
// Only meaningful for page note links; whole-note and file/web links carry the
// literal "none".
func (l *Link) TargetPageID() string { return l.Metadata.Get("PAGEID") }

// TargetFileID returns the destination file id (LINKFILEID). It equals the
// notebook's FileID for an internal note link; file/web links carry "none".
func (l *Link) TargetFileID() string { return l.Metadata.Get("LINKFILEID") }

// TargetDocPage returns the 0-based page within the linked external document
// (OBJPAGE). Meaningful only for file links, where PAGEID/LINKFILEID are "none"
// and OBJPAGE is the sole page indicator. For note links this value is volatile
// (recomputed on reorder) — prefer TargetPageID; web links carry 0.
func (l *Link) TargetDocPage() int {
	v, _ := strconv.Atoi(l.Metadata.Get("OBJPAGE"))
	return v
}

// FilePathB64 returns the base64-encoded on-device path or URL (LINKFILE).
func (l *Link) FilePathB64() string { return l.Metadata.Get("LINKFILE") }

// Target decodes LINKFILE into the raw destination: an on-device path for note
// and file links, or the verbatim URL for a web link. "" when absent/undecodable.
func (l *Link) Target() string { return decodeB64(l.FilePathB64()) }

// Name is the link's human label, per kind: the full URL for a web link, the
// file basename with extension for a document (e.g. "Book.pdf"), or the note
// name (basename without the .note extension) for a note link. "" when the
// destination is absent/undecodable.
func (l *Link) Name() string {
	t := l.Target()
	if t == "" {
		return ""
	}
	switch k := l.Kind(); {
	case k == LinkWeb:
		return t
	case k.IsNote():
		b := path.Base(t)
		return strings.TrimSuffix(b, path.Ext(b))
	default: // file and unknown: keep the basename (with extension)
		return path.Base(t)
	}
}

// decodeB64 standard-base64-decodes s, returning "" on empty or undecodable input.
func decodeB64(s string) string {
	if s == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return ""
	}
	return string(raw)
}

// parseRectCSV parses a "left,top,width,height" string into a Rect.
func parseRectCSV(s string) (Rect, bool) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return Rect{}, false
	}
	n := make([]int, 4)
	for i, p := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return Rect{}, false
		}
		n[i] = v
	}
	return Rect{X: n[0], Y: n[1], W: n[2], H: n[3]}, true
}
