package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usageLine = "usage: pwgen --length 20 --seed 3 [--charset default]"

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	length := fs.Int("length", 20, "password length (1-128)")
	seed := fs.Int64("seed", 0, "deterministic seed")
	charset := fs.String("charset", "default", "charset preset: default, alnum, alpha, digits")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	password, err := Generate(Options{Length: *length, Seed: *seed, Charset: *charset})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, password)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, usageLine)
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}
