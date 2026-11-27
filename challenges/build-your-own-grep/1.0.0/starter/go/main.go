package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// Options controls matching behaviour. Both fields are filters applied on top of
// the pattern itself.
type Options struct {
	IgnoreCase bool
	Invert     bool
}

// Match reports whether a single line satisfies the pattern.
//
// TODO: implement. See README.md for the required semantics.
func Match(pattern, line string, opts Options) (bool, error) {
	return false, nil
}

// Search reads input and returns the lines accepted by Match, in order.
//
// TODO: implement. See README.md for the required semantics.
func Search(pattern string, input io.Reader, opts Options) ([]string, error) {
	return nil, nil
}

// main is complete on purpose. The command-line plumbing is not the lesson;
// the matching engine is.
func main() {
	ignoreCase := flag.Bool("i", false, "ignore case distinctions")
	invert := flag.Bool("v", false, "select lines that do not match")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: grep [-i] [-v] PATTERN [FILE...]")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(2)
	}

	opts := Options{IgnoreCase: *ignoreCase, Invert: *invert}
	pattern := flag.Arg(0)
	files := flag.Args()[1:]

	if len(files) == 0 {
		if err := searchStream(pattern, os.Stdin, opts); err != nil {
			fmt.Fprintf(os.Stderr, "grep: %v\n", err)
			os.Exit(1)
		}
		return
	}

	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "grep: %s: %v\n", name, err)
			os.Exit(1)
		}
		err = searchStream(pattern, f, opts)
		f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "grep: %v\n", err)
			os.Exit(1)
		}
	}
}

func searchStream(pattern string, r io.Reader, opts Options) error {
	lines, err := Search(pattern, r, opts)
	if err != nil {
		return err
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	return nil
}
