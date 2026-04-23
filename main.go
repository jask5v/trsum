package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("trsum", flag.ContinueOnError)
	fs.SetOutput(stderr)
	group := fs.String("group", "route", "group key: route, method, or status")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: trsum traces.jsonl --group route")
	}
	fmt.Fprintf(stdout, "group=%s input=%s\n", *group, fs.Arg(0))
	return nil
}
