package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `evaldiff compares two evaluation runs and flags regressed cases.

usage:
  evaldiff base.json new.json --threshold 0.02

exit codes:
  0  no regressions
  1  regressions found
  2  usage or input error
`

type options struct {
	base      string
	next      string
	threshold float64
	format    string
	quiet     bool
}

func parseArgs(argv []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet("evaldiff", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Float64Var(&opts.threshold, "threshold", 0.02, "score drop that counts as a regression")
	fs.StringVar(&opts.format, "format", "text", "output format: text or json")
	fs.BoolVar(&opts.quiet, "quiet", false, "print only the summary line")
	if err := fs.Parse(argv); err != nil {
		return opts, err
	}
	rest := fs.Args()
	if len(rest) != 2 {
		return opts, fmt.Errorf("expected base and new run files, got %d", len(rest))
	}
	opts.base, opts.next = rest[0], rest[1]
	if opts.threshold < 0 {
		return opts, fmt.Errorf("threshold must not be negative")
	}
	if opts.format != "text" && opts.format != "json" {
		return opts, fmt.Errorf("unknown format %q", opts.format)
	}
	return opts, nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(argv []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		fmt.Fprint(stderr, usageText)
		return 2
	}
	base, err := LoadRun(opts.base)
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}
	next, err := LoadRun(opts.next)
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}
	rep := Compare(base, next, opts.threshold)
	if opts.format == "json" {
		if err := writeJSON(stdout, rep); err != nil {
			fmt.Fprintln(stderr, "evaldiff:", err)
			return 2
		}
	} else {
		writeText(stdout, rep, opts.quiet)
	}
	if rep.HasRegressions() {
		return 1
	}
	return 0
}

func writeJSON(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

func writeText(w io.Writer, rep Report, quiet bool) {
	if !quiet {
		fmt.Fprintf(w, "base: %s\nnext: %s\nthreshold: %.4f\n", rep.Base, rep.Next, rep.Threshold)
		groups := []struct {
			label  string
			deltas []Delta
		}{
			{"regressed", rep.Regressions},
			{"improved", rep.Improvements},
			{"added", rep.Added},
			{"removed", rep.Removed},
		}
		for _, g := range groups {
			if len(g.deltas) == 0 {
				continue
			}
			fmt.Fprintf(w, "\n%s (%d)\n", g.label, len(g.deltas))
			for _, d := range g.deltas {
				fmt.Fprintf(w, "  %-32s %s\n", d.Case, describe(d))
			}
		}
	}
	fmt.Fprintf(w, "\n%d regressed, %d improved, %d unchanged, %d added, %d removed\n",
		len(rep.Regressions), len(rep.Improvements), rep.Unchanged, len(rep.Added), len(rep.Removed))
}

func describe(d Delta) string {
	if d.Next == 0 && d.Base != 0 {
		return fmt.Sprintf("was %.4f", d.Base)
	}
	if d.Base == 0 && d.Next != 0 {
		return fmt.Sprintf("new score %.4f", d.Next)
	}
	return fmt.Sprintf("%.4f -> %.4f (%+.4f)", d.Base, d.Next, d.Change)
}
