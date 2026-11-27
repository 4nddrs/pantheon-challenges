package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

// Exported error values. The tests match against these with errors.Is, so their
// identity is part of the contract. Do not replace them with ad-hoc strings.
var (
	ErrUnterminatedQuote = errors.New("unterminated quote")
	ErrDanglingEscape    = errors.New("dangling escape at end of line")
	ErrEmptyStage        = errors.New("empty pipeline stage")
	ErrCommandNotFound   = errors.New("command not found")
	ErrPipelineExecution = errors.New("pipeline execution is not supported")
)

// Parse splits a command line into words, honouring quoting and escapes.
//
// TODO: implement. See README.md for the exact rules.
func Parse(line string) ([]string, error) {
	return nil, nil
}

// SplitPipeline splits a line into pipeline stages, then parses each stage.
// Pipes inside quotes are not separators.
//
// TODO: implement. See README.md for the exact rules.
func SplitPipeline(line string) ([][]string, error) {
	return nil, nil
}

// Shell executes builtins for a single command stage.
//
// The function fields exist so behaviour can be substituted in tests. Never call
// os.Getenv, os.Getwd or os.Chdir directly from this type.
type Shell struct {
	Out    io.Writer
	Getenv func(string) (string, bool)
	Getwd  func() (string, error)
	Chdir  func(string) error
}

// NewShell returns a Shell wired to the real process environment.
func NewShell(out io.Writer) *Shell {
	return &Shell{
		Out:    out,
		Getenv: os.LookupEnv,
		Getwd:  os.Getwd,
		Chdir:  os.Chdir,
	}
}

// Run executes one line, reporting whether the shell should exit.
//
// TODO: implement. See README.md for the exact rules.
func (s *Shell) Run(line string) (quit bool, err error) {
	return false, nil
}

// main is a working REPL skeleton. It is not graded; it exists so you can try
// your implementation by hand.
func main() {
	sh := NewShell(os.Stdout)
	in := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("$ ")
		if !in.Scan() {
			fmt.Println()
			return
		}
		quit, err := sh.Run(in.Text())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if quit {
			return
		}
	}
}
