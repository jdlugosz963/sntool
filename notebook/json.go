package notebook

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
	Rect          Rect   `json:"rect"`
	Kind          string `json:"kind"`             // "note" | "file" | "web" | "unknown"
	Target        string `json:"target,omitempty"` // decoded LINKFILE: device path or URL
	TargetPageID  string `json:"targetPageId,omitempty"`
	TargetFileID  string `json:"targetFileId,omitempty"`
	TargetDocPage *int   `json:"targetDocPage,omitempty"` // 0-based page in the linked document (file links only)
	Internal      bool   `json:"internal"`
	Name          string `json:"name,omitempty"`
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
		lv := LinkView{
			Rect:   r,
			Kind:   l.Kind().String(),
			Target: l.Target(),
			Name:   l.Name(),
		}
		// PAGEID/LINKFILEID only carry a real target for note links; file/web
		// links (and a whole-note link's PAGEID) store the literal "none".
		if l.Kind().IsNote() {
			if l.Kind() == LinkNote {
				lv.TargetPageID = l.TargetPageID()
			}
			lv.TargetFileID = l.TargetFileID()
			lv.Internal = l.TargetFileID() == n.FileID()
		}
		// For file links (pdf/epub) the target page inside the document is the
		// only page indicator; OBJPAGE holds it (0-based).
		if l.Kind() == LinkFile {
			p := l.TargetDocPage()
			lv.TargetDocPage = &p
		}
		p.Links = append(p.Links, lv)
	}
	v.Pages = pages
	return v
}
