package notebook

import (
	"encoding/base64"
	"path"
	"strings"
)

// View is a clean, JSON-serializable projection of a Notebook's metadata, with
// titles/keywords/links attached to the pages they belong to. It is the shape
// emitted by `sntool analyze`.
type View struct {
	Signature string     `json:"signature"`
	Type      string     `json:"type"`
	FileID    string     `json:"fileId"`
	Device    string     `json:"device"`
	Width     int        `json:"width"`
	Height    int        `json:"height"`
	Pages     []PageView `json:"pages"`
}

// PageView is one page in a View.
type PageView struct {
	Index       int           `json:"index"`  // 0-based
	Number      int           `json:"number"` // 1-based
	ID          string        `json:"id"`
	Starred     bool          `json:"starred"`
	Orientation string        `json:"orientation"`
	Style       string        `json:"style"`
	Protocol    string        `json:"protocol"`
	Titles      []TitleView   `json:"titles,omitempty"`
	Keywords    []KeywordView `json:"keywords,omitempty"`
	Links       []LinkView    `json:"links,omitempty"`
}

// TitleView is a handwritten title region.
type TitleView struct {
	Rect  Rect `json:"rect"`
	Level int  `json:"level"`
	Seq   int  `json:"seq"`
}

// KeywordView is decoded keyword text.
type KeywordView struct {
	Text string `json:"text"`
}

// LinkView is a link target.
type LinkView struct {
	Rect         Rect   `json:"rect"`
	TargetPageID string `json:"targetPageId,omitempty"`
	TargetFileID string `json:"targetFileId,omitempty"`
	Internal     bool   `json:"internal"`
	Name         string `json:"name,omitempty"`
}

// View builds the serializable projection of the notebook.
func (n *Notebook) View() View {
	v := View{
		Signature: n.Signature,
		Type:      n.Type,
		FileID:    n.FileID(),
		Device:    n.Device(),
		Width:     n.Width(),
		Height:    n.Height(),
	}
	pages := make([]PageView, len(n.Pages))
	for i, p := range n.Pages {
		pages[i] = PageView{
			Index:       p.Index,
			Number:      p.Index + 1,
			ID:          p.PageID(),
			Starred:     p.Starred(),
			Orientation: p.Orientation(),
			Style:       p.Style(),
			Protocol:    p.Protocol(),
		}
	}
	at := func(page int) *PageView {
		if page < 0 || page >= len(pages) {
			return nil
		}
		return &pages[page]
	}
	for _, t := range n.Titles {
		p := at(t.PageNumber)
		if p == nil {
			continue
		}
		r, _ := t.Rect()
		p.Titles = append(p.Titles, TitleView{Rect: r, Level: t.Level(), Seq: t.Seq()})
	}
	for _, k := range n.Keywords {
		p := at(k.PageNumber)
		if p == nil {
			continue
		}
		p.Keywords = append(p.Keywords, KeywordView{Text: k.Text()})
	}
	for _, l := range n.Links {
		p := at(l.PageNumber)
		if p == nil {
			continue
		}
		r, _ := l.Rect()
		p.Links = append(p.Links, LinkView{
			Rect:         r,
			TargetPageID: l.TargetPageID(),
			TargetFileID: l.TargetFileID(),
			Internal:     l.TargetFileID() == n.FileID(),
			Name:         LinkName(l.FilePathB64()),
		})
	}
	v.Pages = pages
	return v
}

// LinkName decodes a base64 LINKFILE (an on-device path like
// "/storage/emulated/0/Note/linked-note.note") into the bare note name
// "linked-note". It returns "" for empty or undecodable input.
func LinkName(b64 string) string {
	if b64 == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ""
	}
	base := path.Base(string(raw))
	return strings.TrimSuffix(base, path.Ext(base))
}
