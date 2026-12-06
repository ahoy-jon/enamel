package fs

import (
	"bytes"
	_ "embed"
	"fmt"
	iofs "io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"github.com/bmatcuk/doublestar/v4"

	"github.com/ahoy-jon/enamel/internal/lint"
)

//go:embed schema.cue
var schemaSource string

const (
	RuleMustExist    = "fs-must-exist"
	RuleMustNotExist = "fs-must-not-exist"
	RuleGlobNoMatch  = "fs-glob-no-match"
	RuleClosedDir    = "fs-closed-dir"
	RuleUnsafePath   = "fs-unsafe-path"
)

// Spec is the decoded CUE #FsCheck membrane.
type Spec struct {
	MustExist    []string                 `json:"mustExist"`
	MustNotExist []string                 `json:"mustNotExist"`
	GlobsMatch   []string                 `json:"globsMatch"`
	ClosedDirs   map[string]ClosedDirSpec `json:"closedDirs"`
}

// ClosedDirSpec declares the exact set of allowed files in a directory.
type ClosedDirSpec struct {
	Ext      string   `json:"ext"`
	Declared []string `json:"declared"`
}

// Input configures a filesystem membrane check.
type Input struct {
	PackageDir string // Directory containing the CUE package declaring the membrane.
	Expr       string // Optional CUE path inside the package (defaults to package root).
	Root       string // Repository root to validate against (defaults to git toplevel or cwd).
	FilesMode  string // "auto" (default), "git", or "walk".
}

func loadSchema(ctx *cue.Context) (cue.Value, error) {
	v := ctx.CompileString(schemaSource)
	if err := v.Err(); err != nil {
		return cue.Value{}, err
	}
	sv := v.LookupPath(cue.ParsePath("#FsCheck"))
	if err := sv.Err(); err != nil {
		return cue.Value{}, err
	}
	return sv, nil
}

// Run evaluates a CUE-declared #FsCheck membrane against the filesystem under Root.
func Run(in Input) (lint.Report, error) {
	if in.PackageDir == "" {
		return lint.Report{}, fmt.Errorf("package directory is required")
	}
	pkgDir, err := filepath.Abs(in.PackageDir)
	if err != nil {
		return lint.Report{}, err
	}

	spec, err := loadSpec(pkgDir, in.Expr)
	if err != nil {
		return lint.Report{}, err
	}

	root, err := resolveRoot(in.Root)
	if err != nil {
		return lint.Report{}, err
	}

	mode := in.FilesMode
	if mode == "" {
		mode = "auto"
	}
	if mode != "auto" && mode != "git" && mode != "walk" {
		return lint.Report{}, fmt.Errorf("invalid files mode %q (want auto, git, or walk)", mode)
	}

	report := lint.Report{Lint: "fs"}
	checked := 0

	// 1. mustExist
	for _, rel := range spec.MustExist {
		checked++
		clean, err := safeRel(rel)
		if err != nil {
			report.Findings = append(report.Findings, lint.Finding{
				File:     rel,
				Rule:     RuleUnsafePath,
				Severity: lint.SeverityError,
				Message:  err.Error(),
			})
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(clean))); err != nil {
			report.Findings = append(report.Findings, lint.Finding{
				File:     clean,
				Rule:     RuleMustExist,
				Severity: lint.SeverityError,
				Message:  "required path does not exist",
			})
		}
	}

	// 2. mustNotExist
	for _, rel := range spec.MustNotExist {
		checked++
		clean, err := safeRel(rel)
		if err != nil {
			report.Findings = append(report.Findings, lint.Finding{
				File:     rel,
				Rule:     RuleUnsafePath,
				Severity: lint.SeverityError,
				Message:  err.Error(),
			})
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(clean))); err == nil {
			report.Findings = append(report.Findings, lint.Finding{
				File:     clean,
				Rule:     RuleMustNotExist,
				Severity: lint.SeverityError,
				Message:  "forbidden path exists",
			})
		}
	}

	// 3. globsMatch
	if len(spec.GlobsMatch) > 0 {
		candidates, err := listCandidateFiles(root, mode)
		if err != nil {
			return lint.Report{}, fmt.Errorf("listing files under %s: %w", root, err)
		}
		for _, pattern := range spec.GlobsMatch {
			checked++
			if !doublestar.ValidatePattern(pattern) {
				report.Findings = append(report.Findings, lint.Finding{
					File:     pattern,
					Rule:     RuleGlobNoMatch,
					Severity: lint.SeverityError,
					Message:  "invalid glob pattern",
				})
				continue
			}
			matched := false
			for _, f := range candidates {
				if ok, _ := doublestar.Match(pattern, f); ok {
					matched = true
					break
				}
			}
			if !matched {
				report.Findings = append(report.Findings, lint.Finding{
					File:     pattern,
					Rule:     RuleGlobNoMatch,
					Severity: lint.SeverityError,
					Message:  "glob pattern matched no files",
				})
			}
		}
	}

	// 4. closedDirs
	dirKeys := make([]string, 0, len(spec.ClosedDirs))
	for k := range spec.ClosedDirs {
		dirKeys = append(dirKeys, k)
	}
	sort.Strings(dirKeys)

	for _, relDir := range dirKeys {
		checked++
		rule := spec.ClosedDirs[relDir]
		cleanDir, err := safeRel(relDir)
		if err != nil {
			report.Findings = append(report.Findings, lint.Finding{
				File:     relDir,
				Rule:     RuleUnsafePath,
				Severity: lint.SeverityError,
				Message:  err.Error(),
			})
			continue
		}
		absDir := filepath.Join(root, filepath.FromSlash(cleanDir))
		info, err := os.Lstat(absDir)
		if err != nil {
			report.Findings = append(report.Findings, lint.Finding{
				File:     cleanDir,
				Rule:     RuleClosedDir,
				Severity: lint.SeverityError,
				Message:  "closed directory does not exist",
			})
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			report.Findings = append(report.Findings, lint.Finding{
				File:     cleanDir,
				Rule:     RuleClosedDir,
				Severity: lint.SeverityError,
				Message:  "closed directory cannot be a symlink",
			})
			continue
		}
		if !info.IsDir() {
			report.Findings = append(report.Findings, lint.Finding{
				File:     cleanDir,
				Rule:     RuleClosedDir,
				Severity: lint.SeverityError,
				Message:  "closed directory target is not a directory",
			})
			continue
		}

		declared := make(map[string]struct{}, len(rule.Declared))
		for _, name := range rule.Declared {
			if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
				report.Findings = append(report.Findings, lint.Finding{
					File:     path.Join(cleanDir, name),
					Rule:     RuleUnsafePath,
					Severity: lint.SeverityError,
					Message:  fmt.Sprintf("declared entry %q must be a bare basename", name),
				})
				continue
			}
			declared[name] = struct{}{}
		}

		entries, err := os.ReadDir(absDir)
		if err != nil {
			return lint.Report{}, err
		}
		onDisk := make(map[string]struct{})
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if rule.Ext != "" && !strings.HasSuffix(name, rule.Ext) {
				continue
			}
			onDisk[name] = struct{}{}
			if _, ok := declared[name]; !ok {
				report.Findings = append(report.Findings, lint.Finding{
					File:     path.Join(cleanDir, name),
					Rule:     RuleClosedDir,
					Severity: lint.SeverityError,
					Message:  "undeclared file in closed directory",
				})
			}
		}

		for name := range declared {
			if _, ok := onDisk[name]; !ok {
				report.Findings = append(report.Findings, lint.Finding{
					File:     path.Join(cleanDir, name),
					Rule:     RuleClosedDir,
					Severity: lint.SeverityError,
					Message:  "declared file missing from closed directory",
				})
			}
		}
	}

	report.Finalize(checked)
	return report, nil
}

func loadSpec(pkgDir, expr string) (Spec, error) {
	insts := load.Instances([]string{"."}, &load.Config{Dir: pkgDir})
	if len(insts) == 0 {
		return Spec{}, fmt.Errorf("no CUE package found in %s", pkgDir)
	}
	if insts[0].Err != nil {
		return Spec{}, fmt.Errorf("loading %s: %w", pkgDir, insts[0].Err)
	}

	ctx := cuecontext.New()
	val := ctx.BuildInstance(insts[0])
	if err := val.Err(); err != nil {
		return Spec{}, fmt.Errorf("building %s: %w", pkgDir, err)
	}

	if expr != "" {
		val = val.LookupPath(cue.ParsePath(expr))
		if !val.Exists() {
			return Spec{}, fmt.Errorf("expression %q not found in %s", expr, pkgDir)
		}
	}

	schema, err := loadSchema(ctx)
	if err != nil {
		return Spec{}, fmt.Errorf("loading embedded #FsCheck schema: %w", err)
	}

	unified := schema.Unify(val)
	if err := unified.Validate(cue.Concrete(true)); err != nil {
		return Spec{}, fmt.Errorf("membrane validation failed: %w", err)
	}

	var spec Spec
	if err := unified.Decode(&spec); err != nil {
		return Spec{}, fmt.Errorf("decoding #FsCheck spec: %w", err)
	}
	return spec, nil
}

func resolveRoot(explicit string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = cwd
	if out, err := cmd.Output(); err == nil {
		if top := strings.TrimSpace(string(out)); top != "" {
			return top, nil
		}
	}
	return cwd, nil
}

func safeRel(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty relative path")
	}
	slash := filepath.ToSlash(p)
	if strings.HasPrefix(slash, "/") || filepath.IsAbs(p) {
		return "", fmt.Errorf("absolute path %q is not allowed", p)
	}
	clean := path.Clean(slash)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("path %q escapes repository root", p)
	}
	return clean, nil
}

func listCandidateFiles(root, mode string) ([]string, error) {
	if mode == "git" || mode == "auto" {
		if files, ok := listGitFiles(root); ok {
			return files, nil
		}
		if mode == "git" {
			return nil, fmt.Errorf("git ls-files failed in %s", root)
		}
	}
	return walkFiles(root)
}

func listGitFiles(root string) ([]string, bool) {
	cmd := exec.Command("git", "ls-files", "-co", "--exclude-standard", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	raw := bytes.Split(out, []byte{0})
	files := make([]string, 0, len(raw))
	for _, entry := range raw {
		if len(entry) == 0 {
			continue
		}
		files = append(files, string(entry))
	}
	sort.Strings(files)
	return files, true
}

func walkFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(p string, d iofs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "target":
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}
