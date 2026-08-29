package main

import (
	"fmt"
	"os"

	"github.com/derekmartinsdev/duckdb_deltalake/codegen"
	"github.com/derekmartinsdev/duckdb_deltalake/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: transpiler <input.sprk>\n")
		os.Exit(1)
	}

	path := os.Args[1]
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