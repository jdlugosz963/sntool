package parser

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

// TestAgainstOracle cross-checks metadata extraction against the reference
// `supernote-tool` on real sample files. It is opt-in: set SNTOOL_SAMPLES to a
// directory of .note files. Skipped when the env var or the binary is absent.
func TestAgainstOracle(t *testing.T) {
	dir := os.Getenv("SNTOOL_SAMPLES")
	if dir == "" {
		t.Skip("set SNTOOL_SAMPLES to a directory of .note files to run")
	}
	if _, err := exec.LookPath("supernote-tool"); err != nil {
		t.Skip("supernote-tool not in PATH")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.note"))
	if len(files) == 0 {
		t.Skipf("no .note files in %s", dir)
	}
	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			nb, err := ParseFile(f, Loose)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			v := nb.View()

			out, err := exec.Command("supernote-tool", "analyze", f).Output()
			if err != nil {
				t.Fatalf("oracle: %v", err)
			}
			var o oracleOut
			if err := json.Unmarshal(out, &o); err != nil {
				t.Fatalf("oracle json: %v", err)
			}

			if v.Signature != o.Signature {
				t.Errorf("signature = %q, oracle %q", v.Signature, o.Signature)
			}
			if v.FileID != o.Header["FILE_ID"] {
				t.Errorf("fileId = %q, oracle %q", v.FileID, o.Header["FILE_ID"])
			}
			if len(v.Pages) != len(o.Pages) {
				t.Fatalf("page count = %d, oracle %d", len(v.Pages), len(o.Pages))
			}
			for i := range v.Pages {
				if op := rawString(o.Pages[i]["PAGEID"]); v.Pages[i].ID != op {
					t.Errorf("page %d id = %q, oracle %q", i, v.Pages[i].ID, op)
				}
			}

			var ourKw []string
			for _, p := range v.Pages {
				for _, k := range p.Keywords {
					ourKw = append(ourKw, k.Text)
				}
			}
			var oracleKw []string
			for _, k := range o.Footer.Keywords {
				oracleKw = append(oracleKw, k["KEYWORD"])
			}
			sort.Strings(ourKw)
			sort.Strings(oracleKw)
			if !equalStrings(ourKw, oracleKw) {
				t.Errorf("keywords = %v, oracle %v", ourKw, oracleKw)
			}

			ourTitles, ourLinks := 0, 0
			for _, p := range v.Pages {
				ourTitles += len(p.Titles)
				ourLinks += len(p.Links)
			}
			if ourTitles != len(o.Footer.Titles) {
				t.Errorf("title count = %d, oracle %d", ourTitles, len(o.Footer.Titles))
			}
			if ourLinks != len(o.Footer.Links) {
				t.Errorf("link count = %d, oracle %d", ourLinks, len(o.Footer.Links))
			}
		})
	}
}

type oracleOut struct {
	Signature string                       `json:"__signature__"`
	Header    map[string]string            `json:"__header__"`
	Footer    oracleFooter                 `json:"__footer__"`
	Pages     []map[string]json.RawMessage `json:"__pages__"`
}

// rawString unmarshals a JSON string value, returning "" on any other shape.
func rawString(r json.RawMessage) string {
	var s string
	if json.Unmarshal(r, &s) == nil {
		return s
	}
	return ""
}

type oracleFooter struct {
	Titles   []map[string]string `json:"__titles__"`
	Keywords []map[string]string `json:"__keywords__"`
	Links    []map[string]string `json:"__links__"`
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
