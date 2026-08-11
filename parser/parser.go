// Package parser walks the block tree of a .note file and produces a
// notebook.Notebook. It supports the two container families behind one entry
// point: the layered X-series (SN_FILE_VER_*) and the original flat series
// (SN_FILE_ASA_*).
package parser

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jdlugosz963/sntool/format"
	"github.com/jdlugosz963/sntool/notebook"
)

// Policy controls how an unrecognized signature is handled.
type Policy int

const (
	// Strict rejects any signature not in the known list.
	Strict Policy = iota
	// Loose accepts a signature that merely matches the family pattern,
	// treating it as the latest known signature of that family.
	Loose
)

// sigLen is the fixed byte length of every signature (e.g. SN_FILE_VER_20230015).
const sigLen = 20

var (
	xSigPattern   = regexp.MustCompile(`^SN_FILE_VER_\d{8}$`)
	asaSigPattern = regexp.MustCompile(`^SN_FILE_ASA_\d{8}$`)

	// xSignatures are the known X-series signatures, oldest to newest.
	xSignatures = []string{
		"SN_FILE_VER_20200001", "SN_FILE_VER_20200005", "SN_FILE_VER_20200006",
		"SN_FILE_VER_20200007", "SN_FILE_VER_20200008", "SN_FILE_VER_20210009",
		"SN_FILE_VER_20210010", "SN_FILE_VER_20220011", "SN_FILE_VER_20220013",
		"SN_FILE_VER_20230014", "SN_FILE_VER_20230015", "SN_FILE_VER_20260016",
	}
	asaSignatures = []string{"SN_FILE_ASA_20190529"}
)

// ParseFile reads and parses the .note file at path.
func ParseFile(path string, policy Policy) (*notebook.Notebook, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data, policy)
}

// Parse parses a whole .note file image. It dispatches to the X-series parser
// when the signature at offset 4 matches, otherwise to the ASA parser.
func Parse(data []byte, policy Policy) (*notebook.Notebook, error) {
	if sig, ok := detectSignature(data, 4, xSigPattern, xSignatures, policy); ok {
		return parseX(data, sig)
	}
	if sig, ok := detectSignature(data, 0, asaSigPattern, asaSignatures, policy); ok {
		return parseASA(data, sig)
	}
	return nil, fmt.Errorf("unsupported .note signature")
}

// detectSignature reads the fixed-length signature at offset and resolves it
// against the known list (or, under Loose policy, the family pattern).
func detectSignature(data []byte, offset int, pattern *regexp.Regexp, known []string, policy Policy) (string, bool) {
	if offset+sigLen > len(data) {
		return "", false
	}
	s := string(data[offset : offset+sigLen])
	for _, k := range known {
		if s == k {
			return s, true
		}
	}
	if policy == Loose && pattern.MatchString(s) {
		return known[len(known)-1], true // treat as latest known
	}
	return "", false
}

// parseX parses a layered X-series notebook.
func parseX(data []byte, signature string) (*notebook.Notebook, error) {
	nb := &notebook.Notebook{Signature: signature, Type: fileType(data)}

	footerAddr, err := format.FooterAddress(data)
	if err != nil {
		return nil, err
	}
	if nb.Footer, err = format.ReadParams(data, footerAddr); err != nil {
		return nil, fmt.Errorf("footer: %w", err)
	}
	if nb.Header, err = format.ReadParams(data, atoi(nb.Footer.Get("FILE_FEATURE"))); err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}

	if nb.Cover, err = readCover(data, nb.Footer); err != nil {
		return nil, err
	}
	for i, addr := range pageAddressesX(nb.Footer) {
		p, err := parsePageX(data, i, addr)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i, err)
		}
		nb.Pages = append(nb.Pages, p)
	}
	if err := parseAnnotations(data, nb); err != nil {
		return nil, err
	}
	return nb, nil
}

// pageAddressesX returns page block addresses in page order, taken from the
// footer's PAGE<n> keys sorted by their numeric suffix.
func pageAddressesX(footer format.Params) []int {
	type entry struct{ n, addr int }
	var es []entry
	for k, vals := range footer {
		if !strings.HasPrefix(k, "PAGE") {
			continue
		}
		n, err := strconv.Atoi(k[len("PAGE"):])
		if err != nil {
			continue // e.g. a non-numeric PAGE* key
		}
		for _, v := range vals {
			es = append(es, entry{n, atoi(v)})
		}
	}
	sort.Slice(es, func(i, j int) bool { return es[i].n < es[j].n })
	addrs := make([]int, len(es))
	for i, e := range es {
		addrs[i] = e.addr
	}
	return addrs
}

// parsePageX parses one layered page block and loads its layer bitmaps and
// auxiliary (total-path, recognition) blocks.
func parsePageX(data []byte, index, addr int) (*notebook.Page, error) {
	meta, err := format.ReadParams(data, addr)
	if err != nil {
		return nil, err
	}
	p := &notebook.Page{Index: index, Metadata: meta}
	for _, name := range notebook.LayerNames {
		lmeta, err := format.ReadParams(data, atoi(meta.Get(name)))
		if err != nil {
			return nil, err
		}
		layer := &notebook.Layer{Metadata: lmeta}
		if layer.Content, err = format.ReadBlock(data, atoi(lmeta.Get("LAYERBITMAP"))); err != nil {
			return nil, err
		}
		p.Layers = append(p.Layers, layer)
	}
	if p.TotalPath, err = format.ReadBlock(data, atoi(meta.Get("TOTALPATH"))); err != nil {
		return nil, err
	}
	if p.RecognFile, err = format.ReadBlock(data, atoi(meta.Get("RECOGNFILE"))); err != nil {
		return nil, err
	}
	if p.RecognText, err = format.ReadBlock(data, atoi(meta.Get("RECOGNTEXT"))); err != nil {
		return nil, err
	}
	return p, nil
}

// parseAnnotations reads the note's titles, keywords and links from the footer.
// Each annotation's page is the first 4-digit group of its footer key (1-based).
func parseAnnotations(data []byte, nb *notebook.Notebook) error {
	for _, k := range sortedKeys(nb.Footer, "TITLE_") {
		for _, v := range nb.Footer[k] {
			meta, err := format.ReadParams(data, atoi(v))
			if err != nil {
				return err
			}
			content, err := format.ReadBlock(data, atoi(meta.Get("TITLEBITMAP")))
			if err != nil {
				return err
			}
			nb.Titles = append(nb.Titles, &notebook.Title{Annotation: notebook.Annotation{
				Metadata: meta, Content: content, PageNumber: keyPage(k, "TITLE_"),
			}})
		}
	}
	for _, k := range sortedKeys(nb.Footer, "KEYWORD_") {
		for _, v := range nb.Footer[k] {
			meta, err := format.ReadParams(data, atoi(v))
			if err != nil {
				return err
			}
			// The keyword block's KEYWORD field is unreliable; the decoded text
			// is the content block referenced by KEYWORDSITE.
			text, err := format.ReadBlock(data, atoi(meta.Get("KEYWORDSITE")))
			if err != nil {
				return err
			}
			meta["KEYWORD"] = []string{string(text)}
			nb.Keywords = append(nb.Keywords, &notebook.Keyword{Annotation: notebook.Annotation{
				Metadata: meta, Content: text, PageNumber: keyPage(k, "KEYWORD_"),
			}})
		}
	}
	for _, k := range sortedKeys(nb.Footer, "LINKO_") {
		for _, v := range nb.Footer[k] {
			meta, err := format.ReadParams(data, atoi(v))
			if err != nil {
				return err
			}
			content, err := format.ReadBlock(data, atoi(meta.Get("LINKBITMAP")))
			if err != nil {
				return err
			}
			nb.Links = append(nb.Links, &notebook.Link{Annotation: notebook.Annotation{
				Metadata: meta, Content: content, PageNumber: keyPage(k, "LINKO_"),
			}})
		}
	}
	return nil
}

// readCover loads the cover image referenced by the footer (COVER_2 preferred).
func readCover(data []byte, footer format.Params) ([]byte, error) {
	addr := footer.Get("COVER_2")
	if addr == "" {
		addr = footer.Get("COVER_1")
	}
	return format.ReadBlock(data, atoi(addr))
}

// sortedKeys returns footer keys with the given prefix, sorted lexically (which
// orders them by their fixed-width numeric suffix groups).
func sortedKeys(footer format.Params, prefix string) []string {
	var keys []string
	for k := range footer {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// keyPage extracts the 0-based page number from an annotation footer key, whose
// first 4-digit group after prefix is the 1-based page.
func keyPage(key, prefix string) int {
	digits := key[len(prefix):]
	if len(digits) < 4 {
		return -1
	}
	n, err := strconv.Atoi(digits[:4])
	if err != nil {
		return -1
	}
	return n - 1
}

// fileType returns the 4-byte file type marker at the start of the file.
func fileType(data []byte) string {
	if len(data) < 4 {
		return ""
	}
	return string(data[:4])
}

// atoi parses a base-10 int, returning 0 for empty or malformed input (matching
// the format's use of "0"/absent addresses as the "no block" sentinel).
func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
