package bottom

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"github.com/ahoy-jon/enamel/internal/lint"
)

const (
	RuleBottomInList          = "bottom-in-list"
	RuleBottomCompare         = "bottom-compare"
	RuleBottomCompareComputed = "bottom-compare-computed"
	RuleParseError            = "parse-error"
)

// Input configures a lint-bottom run.
type Input struct {
	Dir    string   // Base directory for resolving relative paths (defaults to cwd).
	Paths  []string // Files or directories to inspect (defaults to ["."]).
	Strict bool     // Escalate bottom-compare warnings to errors.
}

// Run checks all discovered .cue files for silent bottom-swallowing constructs.
func Run(in Input) (lint.Report, error) {
	dir := in.Dir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return lint.Report{}, err
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return lint.Report{}, err
	}

	paths := in.Paths
	if len(paths) == 0 {
		paths = []string{"."}
	}

	files, err := collectCueFiles(dir, paths)
	if err != nil {
		return lint.Report{}, err
	}

	report := lint.Report{Lint: "bottom"}
	for _, absPath := range files {
		display := displayPath(dir, absPath)
		findings := checkFile(absPath, display, in.Strict)
		report.Findings = append(report.Findings, findings...)
	}
	report.Finalize(len(files))
	return report, nil
}

func checkFile(absPath, display string, strict bool) []lint.Finding {
	src, err := os.ReadFile(absPath)
	if err != nil {
		return []lint.Finding{{
			File:     display,
			Rule:     RuleParseError,
			Severity: lint.SeverityError,
			Message:  fmt.Sprintf("reading file: %v", err),
		}}
	}

	file, err := parser.ParseFile(absPath, src, parser.ParseComments)
	if err != nil {
		return parseErrorFindings(err, display)
	}

	astutil.Resolve(file, func(token.Pos, string, ...any) {})

	compareSeverity := lint.SeverityWarning
	if strict {
		compareSeverity = lint.SeverityError
	}

	var findings []lint.Finding
	ast.Walk(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ListLit:
			for _, elt := range x.Elts {
				if bot, ok := unwrapParens(elt).(*ast.BottomLit); ok {
					pos := bot.Pos()
					findings = append(findings, lint.Finding{
						File:     display,
						Line:     pos.Line(),
						Col:      pos.Column(),
						Rule:     RuleBottomInList,
						Severity: lint.SeverityError,
						Message:  "explicit _|_ inside list literal can mask validation failures",
					})
				}
			}
		case *ast.BinaryExpr:
			if x.Op != token.EQL && x.Op != token.NEQ {
				return true
			}
			var other ast.Expr
			switch {
			case isBottom(x.X):
				other = x.Y
			case isBottom(x.Y):
				other = x.X
			default:
				return true
			}
			pos := x.Pos()
			if isComputedOperand(other) {
				findings = append(findings, lint.Finding{
					File:     display,
					Line:     pos.Line(),
					Col:      pos.Column(),
					Rule:     RuleBottomCompareComputed,
					Severity: compareSeverity,
					Message:  fmt.Sprintf("comparing computed expression against _|_ with %s swallows errors", x.Op),
				})
			} else {
				findings = append(findings, lint.Finding{
					File:     display,
					Line:     pos.Line(),
					Col:      pos.Column(),
					Rule:     RuleBottomCompare,
					Severity: compareSeverity,
					Message:  fmt.Sprintf("comparing path against _|_ with %s can silently swallow errors", x.Op),
				})
			}
		}
		return true
	}, nil)

	return findings
}

func isBottom(e ast.Expr) bool {
	_, ok := unwrapParens(e).(*ast.BottomLit)
	return ok
}

func unwrapParens(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

// isComputedOperand reports whether e unwraps to a let-clause reference or a non-path expression.
func isComputedOperand(e ast.Expr) bool {
	cur := unwrapParens(e)
	for {
		switch x := cur.(type) {
		case *ast.SelectorExpr:
			cur = unwrapParens(x.X)
		case *ast.IndexExpr:
			cur = unwrapParens(x.X)
		case *ast.Ident:
			_, isLet := x.Node.(*ast.LetClause)
			return isLet
		default:
			return true
		}
	}
}

func parseErrorFindings(err error, display string) []lint.Finding {
	var findings []lint.Finding
	for _, ce := range cueerrors.Errors(err) {
		pos := ce.Position()
		formatStr, args := ce.Msg()
		findings = append(findings, lint.Finding{
			File:     display,
			Line:     pos.Line(),
			Col:      pos.Column(),
			Rule:     RuleParseError,
			Severity: lint.SeverityError,
			Message:  fmt.Sprintf(formatStr, args...),
		})
	}
	if len(findings) == 0 {
		findings = append(findings, lint.Finding{
			File:     display,
			Rule:     RuleParseError,
			Severity: lint.SeverityError,
			Message:  err.Error(),
		})
	}
	return findings
}

func collectCueFiles(baseDir string, inputs []string) ([]string, error) {
	seen := make(map[string]struct{})
	var files []string

	for _, raw := range inputs {
		target := raw
		if !filepath.IsAbs(target) {
			target = filepath.Join(baseDir, target)
		}
		info, err := os.Stat(target)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if strings.HasSuffix(target, ".cue") {
				if _, ok := seen[target]; !ok {
					seen[target] = struct{}{}
					files = append(files, target)
				}
			}
			continue
		}

		err = filepath.WalkDir(target, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				name := d.Name()
				if name == ".git" || name == "cue.mod" || name == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), ".cue") {
				if _, ok := seen[p]; !ok {
					seen[p] = struct{}{}
					files = append(files, p)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	sort.Strings(files)
	return files, nil
}

func displayPath(baseDir, absPath string) string {
	if rel, err := filepath.Rel(baseDir, absPath); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return absPath
}
