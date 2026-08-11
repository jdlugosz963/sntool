package parser

import (
	"fmt"

	"github.com/jdlugosz963/sntool/format"
	"github.com/jdlugosz963/sntool/notebook"
)

// parseASA parses the original flat (non-layered) SN_FILE_ASA_* series. Its
// framing mirrors the X-series — footer at the file tail, FILE_FEATURE -> header,
// PAGE -> page blocks — but each page carries a single DATA bitmap and PROTOCOL
// instead of five layer blocks, and there are no titles/keywords/links.
//
// No sample ASA files are available; this follows supernotelib's SupernoteParser.
func parseASA(data []byte, signature string) (*notebook.Notebook, error) {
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
	for i, v := range nb.Footer.All("PAGE") {
		meta, err := format.ReadParams(data, atoi(v))
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i, err)
		}
		p := &notebook.Page{Index: i, Metadata: meta}
		if p.Content, err = format.ReadBlock(data, atoi(meta.Get("DATA"))); err != nil {
			return nil, fmt.Errorf("page %d bitmap: %w", i, err)
		}
		nb.Pages = append(nb.Pages, p)
	}
	return nb, nil
}
