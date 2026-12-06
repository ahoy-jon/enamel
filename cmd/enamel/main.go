package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ahoy-jon/enamel/internal/eval"
	"github.com/ahoy-jon/enamel/internal/explain"
	"github.com/ahoy-jon/enamel/internal/where"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "eval":
		return runEval(args[1:], stdout, stderr)
	case "where":
		return runWhere(args[1:], stdout, stderr)
	case "explain", "check":
		return runExplain(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "enamel: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: enamel <command> [flags] [args...]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  eval <cue://uri>       Evaluate and render a canonical cue:// URI")
	fmt.Fprintln(w, "  where <path> [pkgs]    Resolve explicit conjunct sites for a CUE path")
	fmt.Fprintln(w, "  explain [pkgs]         Validate CUE packages and explain failures with provenance")
	fmt.Fprintln(w, "  check [pkgs]           Alias for explain")
}

func runEval(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "working directory used to locate cue.mod")
	asJSON := fs.Bool("json", false, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: enamel eval [--dir <dir>] [--json] <cue://uri>")
		return 2
	}

	out, err := eval.Run(eval.Input{
		URI: fs.Arg(0),
		Dir: *dir,
	})
	if err != nil {
		fmt.Fprintf(stderr, "enamel eval: %v\n", err)
		return 1
	}

	if *asJSON {
		return writeJSON(stdout, stderr, out)
	}

	fmt.Fprintln(stdout, out.CUE)
	return 0
}

func runWhere(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("where", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "working directory")
	asJSON := fs.Bool("json", false, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: enamel where [--dir <dir>] [--json] <dotted.path> [patterns...]")
		return 2
	}

	out, err := where.Run(where.Input{
		Path:     fs.Arg(0),
		Dir:      *dir,
		Patterns: fs.Args()[1:],
	})
	if err != nil {
		fmt.Fprintf(stderr, "enamel where: %v\n", err)
		return 1
	}

	if *asJSON {
		return writeJSON(stdout, stderr, out)
	}

	for _, m := range out.Matches {
		if m.URI != "" {
			fmt.Fprintln(stdout, m.URI)
		}
		for _, s := range m.Conjuncts {
			suffix := ""
			if m.Fallback {
				suffix = " (schema default)"
			}
			fmt.Fprintf(stdout, "  %s:%d:%d%s\n", s.File, s.Line, s.Col, suffix)
		}
	}
	return 0
}

func runExplain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "working directory")
	asJSON := fs.Bool("json", false, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	out, err := explain.Run(explain.Input{
		Dir:      *dir,
		Patterns: fs.Args(),
	})
	if err != nil {
		fmt.Fprintf(stderr, "enamel explain: %v\n", err)
		return 1
	}

	if *asJSON {
		if code := writeJSON(stdout, stderr, out); code != 0 {
			return code
		}
		if !out.OK {
			return 1
		}
		return 0
	}

	if out.OK {
		fmt.Fprintln(stdout, "ok")
		return 0
	}

	for _, f := range out.Failures {
		header := f.Path
		if f.URI != "" {
			header = f.URI
		}
		if header != "" {
			fmt.Fprintf(stderr, "%s: %s\n", header, f.Message)
		} else {
			fmt.Fprintln(stderr, f.Message)
		}
		for _, pos := range f.Positions {
			fmt.Fprintf(stderr, "  at %s:%d:%d\n", pos.File, pos.Line, pos.Col)
		}
		for _, c := range f.Conjuncts {
			fmt.Fprintf(stderr, "  conjunct %s:%d:%d\n", c.File, c.Line, c.Col)
		}
	}
	return 1
}

func writeJSON(stdout, stderr io.Writer, v any) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(stderr, "enamel: encoding JSON: %v\n", err)
		return 1
	}
	return 0
}
