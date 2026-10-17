package notebook

import (
	"encoding/base64"
	"testing"

	"github.com/jdlugosz963/sntool/format"
)

// b64 standard-base64-encodes s for building synthetic LINKFILE values.
func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// link builds a *Link from a raw metadata map (no real .note fixture needed).
func link(meta map[string]string) *Link {
	p := format.Params{}
	for k, v := range meta {
		p[k] = []string{v}
	}
	return &Link{Annotation: Annotation{Metadata: p}}
}

func TestLinkKindTargetName(t *testing.T) {
	cases := []struct {
		name     string
		meta     map[string]string
		wantKind LinkKind
		wantStr  string
		wantTgt  string
		wantName string
		wantPage int
	}{
		{
			name:     "web url",
			meta:     map[string]string{"LINKTYPE": "4", "LINKFILE": b64("https://example.com"), "LINKFILEID": "none", "PAGEID": "none", "OBJPAGE": "0"},
			wantKind: LinkWeb, wantStr: "web",
			wantTgt: "https://example.com", wantName: "https://example.com",
		},
		{
			name:     "file pdf keeps extension",
			meta:     map[string]string{"LINKTYPE": "2", "LINKFILE": b64("/storage/emulated/0/Document/sub/Some Book.pdf"), "LINKFILEID": "none", "PAGEID": "none", "OBJPAGE": "184"},
			wantKind: LinkFile, wantStr: "file",
			wantTgt: "/storage/emulated/0/Document/sub/Some Book.pdf", wantName: "Some Book.pdf",
			wantPage: 184,
		},
		{
			name:     "file epub keeps extension",
			meta:     map[string]string{"LINKTYPE": "2", "LINKFILE": b64("/storage/emulated/0/Document/sub/Some Book.epub"), "LINKFILEID": "none", "PAGEID": "none"},
			wantKind: LinkFile, wantStr: "file",
			wantTgt: "/storage/emulated/0/Document/sub/Some Book.epub", wantName: "Some Book.epub",
		},
		{
			name:     "note strips .note",
			meta:     map[string]string{"LINKTYPE": "0", "LINKFILE": b64("/storage/emulated/0/Note/linked-note.note"), "LINKFILEID": "F123", "PAGEID": "P1"},
			wantKind: LinkNote, wantStr: "note",
			wantTgt: "/storage/emulated/0/Note/linked-note.note", wantName: "linked-note",
		},
		{
			name:     "absent linktype is unknown, basename kept",
			meta:     map[string]string{"LINKFILE": b64("/storage/emulated/0/x/y.bin")},
			wantKind: LinkUnknown, wantStr: "unknown",
			wantTgt: "/storage/emulated/0/x/y.bin", wantName: "y.bin",
		},
		{
			name:     "linktype 1 is a whole-note link",
			meta:     map[string]string{"LINKTYPE": "1", "LINKFILE": b64("/storage/emulated/0/Note/x.note"), "LINKFILEID": "F123", "PAGEID": "none"},
			wantKind: LinkNoteWhole, wantStr: "note",
			wantTgt: "/storage/emulated/0/Note/x.note", wantName: "x",
		},
		{
			name:     "empty linkfile yields empty name",
			meta:     map[string]string{"LINKTYPE": "4"},
			wantKind: LinkWeb, wantStr: "web",
			wantTgt: "", wantName: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := link(c.meta)
			if got := l.Kind(); got != c.wantKind {
				t.Errorf("Kind() = %d, want %d", got, c.wantKind)
			}
			if got := l.Kind().String(); got != c.wantStr {
				t.Errorf("Kind().String() = %q, want %q", got, c.wantStr)
			}
			if got := l.Target(); got != c.wantTgt {
				t.Errorf("Target() = %q, want %q", got, c.wantTgt)
			}
			if got := l.Name(); got != c.wantName {
				t.Errorf("Name() = %q, want %q", got, c.wantName)
			}
			if got := l.TargetDocPage(); got != c.wantPage {
				t.Errorf("TargetDocPage() = %d, want %d", got, c.wantPage)
			}
		})
	}
}

// TestViewLinks exercises the JSON projection: Internal is true only for a note
// link pointing at the notebook's own FileID, and note-only fields stay blank for
// file/web links.
func TestViewLinks(t *testing.T) {
	const ownID = "FSELF"
	n := &Notebook{
		Header: format.Params{"FILE_ID": {ownID}},
		Pages:  []*Page{{Index: 0, Metadata: format.Params{"PAGEID": {"P0"}}}},
	}
	mk := func(meta map[string]string) *Link {
		l := link(meta)
		l.PageNumber = 0
		return l
	}
	internal := mk(map[string]string{"LINKTYPE": "0", "LINKFILE": b64("/Note/self.note"), "LINKFILEID": ownID, "PAGEID": "P0", "LINKRECT": "0,0,1,1"})
	external := mk(map[string]string{"LINKTYPE": "0", "LINKFILE": b64("/Note/other.note"), "LINKFILEID": "FOTHER", "PAGEID": "P9", "LINKRECT": "0,0,1,1"})
	web := mk(map[string]string{"LINKTYPE": "4", "LINKFILE": b64("https://example.com"), "LINKFILEID": "none", "PAGEID": "none", "OBJPAGE": "0", "LINKRECT": "0,0,1,1"})
	file := mk(map[string]string{"LINKTYPE": "2", "LINKFILE": b64("/Document/Book.pdf"), "LINKFILEID": "none", "PAGEID": "none", "OBJPAGE": "184", "LINKRECT": "0,0,1,1"})
	n.Links = []*Link{internal, external, web, file}

	v := n.View()
	if len(v.Pages) != 1 || len(v.Pages[0].Links) != 4 {
		t.Fatalf("want 1 page with 4 links, got %d pages", len(v.Pages))
	}
	got := v.Pages[0].Links

	if !got[0].Internal || got[0].Kind != "note" || got[0].TargetFileID != ownID {
		t.Errorf("internal link = %+v", got[0])
	}
	if got[1].Internal || got[1].Kind != "note" || got[1].TargetFileID != "FOTHER" {
		t.Errorf("external link = %+v", got[1])
	}
	if got[2].Internal || got[2].Kind != "web" {
		t.Errorf("web link internal/kind = %+v", got[2])
	}
	if got[2].Target != "https://example.com" || got[2].Name != "https://example.com" {
		t.Errorf("web link target/name = %+v", got[2])
	}
	if got[2].TargetFileID != "" || got[2].TargetPageID != "" {
		t.Errorf("web link leaked note-only fields: fileID=%q pageID=%q", got[2].TargetFileID, got[2].TargetPageID)
	}
	// TargetDocPage is set only for file links; note/web links leave it nil.
	if got[0].TargetDocPage != nil || got[1].TargetDocPage != nil || got[2].TargetDocPage != nil {
		t.Errorf("non-file link leaked TargetDocPage: note=%v external=%v web=%v",
			got[0].TargetDocPage, got[1].TargetDocPage, got[2].TargetDocPage)
	}
	if got[3].Kind != "file" || got[3].TargetDocPage == nil || *got[3].TargetDocPage != 184 {
		t.Errorf("file link = %+v (TargetDocPage=%v)", got[3], got[3].TargetDocPage)
	}
	if got[3].Name != "Book.pdf" {
		t.Errorf("file link name = %q, want Book.pdf", got[3].Name)
	}
}
