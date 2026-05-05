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
	asJSON := fs.Bool("json", false, "write summaries as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: trsum traces.jsonl --group route")
	}
	if *group != "route" && *group != "method" && *group != "status" {
		return fmt.Errorf("unsupported group %q", *group)
	}
	file, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer file.Close()
	summaries, err := summarize(file, *group)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(stdout, summaries)
	}
	return writeTable(stdout, summaries)
}
