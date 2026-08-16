package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/shochao/temptable/internal/table"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(stderr)

	from := fs.Int("from", 0, "first Celsius value")
	to := fs.Int("to", 100, "last Celsius value, inclusive")
	step := fs.Int("step", 10, "increment between rows")

	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: temptable --from 0 --to 100 --step 10")
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %v\n", fs.Args())
		return 2
	}

	rows, err := table.Rows(*from, *to, *step)
	if err != nil {
		fmt.Fprintf(stderr, "temptable: %v\n", err)
		return 1
	}
	if err := table.Write(stdout, rows); err != nil {
		fmt.Fprintf(stderr, "temptable: %v\n", err)
		return 1
	}
	return 0
}
