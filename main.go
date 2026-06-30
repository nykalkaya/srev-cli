package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `srev reverses words or runes.

Usage:
  srev [--mode words|runes] <text...>
  printf 'a b\n' | srev --mode words

Flags:
  --mode string   unit to reverse: words or runes (default "words")
  --help          print this message and exit
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("srev", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	mode := fs.String("mode", "words", "unit to reverse")
	help := fs.Bool("help", false, "print usage")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "srev: %v\n", err)
		fmt.Fprint(stderr, usageText)
		return 2
	}
	if *help {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	m, err := ParseMode(*mode)
	if err != nil {
		fmt.Fprintf(stderr, "srev: %v\n", err)
		return 2
	}
	var input string
	if fs.NArg() > 0 {
		input = strings.Join(fs.Args(), " ")
	} else {
		raw, readErr := io.ReadAll(stdin)
		if readErr != nil {
			fmt.Fprintf(stderr, "srev: read stdin: %v\n", readErr)
			return 1
		}
		input = strings.TrimRight(string(raw), "\n")
	}
	fmt.Fprintln(stdout, Reverse(input, m))
	return 0
}
