// Command sntool is the CLI for the sntool library: analyze metadata and
// convert .note pages to PNG/SVG.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/jdlugosz963/sntool/parser"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "analyze":
		err = cmdAnalyze(os.Args[2:])
	case "convert":
		err = cmdConvert(os.Args[2:])
	case "-h", "--help", "help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sntool:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `sntool - Supernote .note tool

usage:
  sntool analyze <file.note>
  sntool convert -t <png|svg> [-n <page>] [-a] [-o <out>] <file.note>
`)
}

// cmdAnalyze prints the notebook metadata as JSON.
func cmdAnalyze(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("analyze: expected one input file")
	}
	nb, err := parser.ParseFile(args[0], parser.Strict)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(nb.View())
}
