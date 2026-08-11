package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jdlugosz963/sntool/notebook"
	"github.com/jdlugosz963/sntool/parser"
	"github.com/jdlugosz963/sntool/render"
)

// cmdConvert renders one or all pages to PNG or SVG.
func cmdConvert(args []string) error {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	typ := fs.String("t", "png", "output type: png|svg")
	number := fs.Int("n", 0, "page number to convert (0-based)")
	all := fs.Bool("a", false, "convert all pages")
	out := fs.String("o", "", "output file (basename for -a); default derived from input")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("convert: expected one input file")
	}
	if *typ != "png" && *typ != "svg" {
		return fmt.Errorf("convert: unknown type %q", *typ)
	}
	input := fs.Arg(0)

	nb, err := parser.ParseFile(input, parser.Loose)
	if err != nil {
		return err
	}
	outBase := *out
	if outBase == "" {
		outBase = strings.TrimSuffix(input, filepath.Ext(input)) + "." + *typ
	}

	if *all {
		total := len(nb.Pages)
		width := len(strconv.Itoa(total))
		base := strings.TrimSuffix(outBase, filepath.Ext(outBase))
		ext := filepath.Ext(outBase)
		for i := 0; i < total; i++ {
			name := fmt.Sprintf("%s_%0*d%s", base, width, i, ext)
			if err := renderPage(nb, i, *typ, name); err != nil {
				return err
			}
		}
		return nil
	}
	return renderPage(nb, *number, *typ, outBase)
}

// renderPage renders one page to path in the given format.
func renderPage(nb *notebook.Notebook, page int, typ, path string) error {
	switch typ {
	case "png":
		img, err := render.Image(nb, page, render.Options{})
		if err != nil {
			return err
		}
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return png.Encode(f, img)
	case "svg":
		svg, err := render.SVG(nb, page, render.Options{})
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(svg), 0o644)
	}
	return fmt.Errorf("unknown type %q", typ)
}
