package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/derekmartinsdev/duckdb_deltalake/codegen"
	"github.com/derekmartinsdev/duckdb_deltalake/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: transpiler <input.sieve>\n")
		os.Exit(1)
	}

	path := os.Args[1]
	typ, known := detectType(path)
	if !known {
		fmt.Fprintf(os.Stderr, "warning: unrecognized file extension for %q, processing anyway\n", path)
	}
	fmt.Fprintf(os.Stderr, "type: %s\n", typ)

	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file %q: %v\n", path, err)
		os.Exit(1)
	}

	p := parser.New(string(content))
	program := p.ParseProgram()

	if errs := p.Errors(); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		os.Exit(1)
	}

	fmt.Print(codegen.Generate(program))
}

func detectType(path string) (string, bool) {
	for _, suffix := range []string{
		".pipeline.sieve",
		".transform.sieve",
		".quality.sieve",
		".schedule.sieve",
	} {
		if strings.HasSuffix(path, suffix) {
			return strings.TrimSuffix(suffix, ".sieve"), true
		}
	}
	return "unknown", false
}