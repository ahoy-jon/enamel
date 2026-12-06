package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ahoy-jon/enamel/internal/eval"
	"github.com/ahoy-jon/enamel/internal/explain"
	"github.com/ahoy-jon/enamel/internal/extract"
	"github.com/ahoy-jon/enamel/internal/lint"
	"github.com/ahoy-jon/enamel/internal/lint/bottom"
	lintfs "github.com/ahoy-jon/enamel/internal/lint/fs"
	"github.com/ahoy-jon/enamel/internal/subsume"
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
	case "subsume":
		return runSubsume(args[1:], stdout, stderr)
	case "lint":
		return runLint(args[1:], stdout, stderr)
	case "extract":
		return runExtract(args[1:], stdout, stderr)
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
	fmt.Fprintln(w, "  subsume [pkgs]         Check CUE constraint subsumption between refs or dirs")
	fmt.Fprintln(w, "  lint <linter> [args]   Run static linters (bottom, fs)")
	fmt.Fprintln(w, "  extract [names...]     Run declared observation generators or check freshness")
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

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func runSubsume(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("subsume", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "working directory")
	fromRef := fs.String("from", "", "baseline git ref")
	toRef := fs.String("to", "", "target git ref (defaults to working tree)")
	fromDir := fs.String("from-dir", "", "baseline directory (non-git comparison)")
	toDir := fs.String("to-dir", "", "target directory (non-git comparison)")
	var ruleGlobs multiFlag
	fs.Var(&ruleGlobs, "rule-glob", "file glob restricting checked top-level constraints (repeatable)")
	asJSON := fs.Bool("json", false, "emit JSON output")
	one := fs.Bool("one", false, "internal single-package worker mode")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	if *one {
		var in subsume.OneInput
		if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
			fmt.Fprintf(stderr, "enamel subsume --one: %v\n", err)
			return 1
		}
		changes := subsume.ComparePackage(in)
		return writeJSON(stdout, stderr, subsume.OneOutput{Changes: changes})
	}

	out, err := subsume.Run(subsume.Input{
		Dir:       *dir,
		FromRef:   *fromRef,
		ToRef:     *toRef,
		FromDir:   *fromDir,
		ToDir:     *toDir,
		Patterns:  fs.Args(),
		RuleGlobs: ruleGlobs,
		Isolate:   true,
	})
	if err != nil {
		fmt.Fprintf(stderr, "enamel subsume: %v\n", err)
		return 1
	}

	if *asJSON {
		if code := writeJSON(stdout, stderr, out); code != 0 {
			return code
		}
		if !out.Safe {
			return 1
		}
		return 0
	}

	for _, c := range out.Changes {
		if c.Verdict == subsume.VerdictEqual {
			continue
		}
		line := fmt.Sprintf("%-12s %s %s", c.Verdict, c.Package, c.Path)
		if c.Reason != "" {
			line += " (" + c.Reason + ")"
		}
		fmt.Fprintln(stdout, line)
	}
	if !out.Safe {
		return 1
	}
	return 0
}

func runLint(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: enamel lint <bottom|fs> [flags] [args...]")
		return 2
	}
	switch args[0] {
	case "bottom":
		return runLintBottom(args[1:], stdout, stderr)
	case "fs":
		return runLintFS(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "enamel lint: unknown linter %q\n", args[0])
		return 2
	}
}

func runLintBottom(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("lint bottom", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "working directory")
	strict := fs.Bool("strict", false, "treat bottom-compare warnings as errors")
	asJSON := fs.Bool("json", false, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	rep, err := bottom.Run(bottom.Input{
		Dir:    *dir,
		Paths:  fs.Args(),
		Strict: *strict,
	})
	if err != nil {
		fmt.Fprintf(stderr, "enamel lint bottom: %v\n", err)
		return 2
	}

	if *asJSON {
		if code := writeJSON(stdout, stderr, rep); code != 0 {
			return code
		}
	} else {
		lint.PrintText(stderr, rep)
	}

	if rep.HasErrors() {
		return 1
	}
	return 0
}

func runLintFS(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("lint fs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	pkgDir := fs.String("package", "", "CUE package directory declaring the #FsCheck membrane")
	expr := fs.String("expr", "", "optional CUE path inside the package")
	root := fs.String("root", "", "repository root to validate against (defaults to git toplevel or cwd)")
	filesMode := fs.String("files", "auto", "file listing mode: auto, git, or walk")
	asJSON := fs.Bool("json", false, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *pkgDir == "" {
		fmt.Fprintln(stderr, "usage: enamel lint fs --package <dir> [--expr <path>] [--root <dir>] [--files auto|git|walk] [--json]")
		return 2
	}

	rep, err := lintfs.Run(lintfs.Input{
		PackageDir: *pkgDir,
		Expr:       *expr,
		Root:       *root,
		FilesMode:  *filesMode,
	})
	if err != nil {
		fmt.Fprintf(stderr, "enamel lint fs: %v\n", err)
		return 2
	}

	if *asJSON {
		if code := writeJSON(stdout, stderr, rep); code != 0 {
			return code
		}
	} else {
		lint.PrintText(stderr, rep)
	}

	if rep.HasErrors() {
		return 1
	}
	return 0
}

func runExtract(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", "enamel.cue", "path to enamel.cue generator config")
	check := fs.Bool("check", false, "fail if running generators mutates or creates files")
	list := fs.Bool("list", false, "list configured generators without running them")
	asJSON := fs.Bool("json", false, "emit JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	out, err := extract.Run(extract.Input{
		ConfigPath: *configPath,
		Names:      fs.Args(),
		Check:      *check,
		List:       *list,
		LogWriter:  stderr,
	})

	if *asJSON {
		if len(out.Generators) > 0 || err == nil {
			if code := writeJSON(stdout, stderr, out); code != 0 {
				return code
			}
		}
		if err != nil {
			if !errors.Is(err, extract.ErrDrift) {
				fmt.Fprintf(stderr, "enamel extract: %v\n", err)
			}
			return 1
		}
		return 0
	}

	for _, g := range out.Generators {
		line := fmt.Sprintf("%-12s %s", g.Status, g.Name)
		if g.Description != "" {
			line += " — " + g.Description
		}
		fmt.Fprintln(stdout, line)
		for _, ch := range g.Changed {
			fmt.Fprintf(stdout, "  changed: %s\n", ch)
		}
	}

	if err != nil {
		fmt.Fprintf(stderr, "enamel extract: %v\n", err)
		return 1
	}
	return 0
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
