package subsume

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"github.com/ahoy-jon/enamel/internal/uri"
)

// Verdict classifies how a CUE constraint changed between two revisions.
type Verdict string

const (
	VerdictEqual        Verdict = "equal"
	VerdictStricter     Verdict = "stricter"
	VerdictLooser       Verdict = "looser"
	VerdictIncomparable Verdict = "incomparable"
	VerdictAdded        Verdict = "added"
	VerdictRemoved      Verdict = "removed"
	VerdictUnknown      Verdict = "unknown"
)

// IsUnsafe reports whether a verdict indicates a potentially unsafe constraint relaxation or loss.
func (v Verdict) IsUnsafe() bool {
	switch v {
	case VerdictLooser, VerdictIncomparable, VerdictRemoved, VerdictUnknown:
		return true
	default:
		return false
	}
}

// Change records the subsumption verdict for one top-level CUE field or definition.
type Change struct {
	Package string  `json:"package"`
	Path    string  `json:"path"`
	Verdict Verdict `json:"verdict"`
	Reason  string  `json:"reason,omitempty"`
}

// Input configures a constraint subsumption check.
type Input struct {
	Dir       string   // Working directory (defaults to cwd).
	FromRef   string   // Git ref for baseline (mutually exclusive with FromDir).
	ToRef     string   // Git ref for target (optional; defaults to working tree when FromRef is set).
	FromDir   string   // Baseline directory (for non-git comparisons).
	ToDir     string   // Target directory (for non-git comparisons).
	Patterns  []string // Package patterns (defaults to ["."]).
	RuleGlobs []string // Optional file globs restricting checked top-level fields.
	Isolate   bool     // Run each package comparison in an isolated subprocess.
}

// Output holds the full subsumption report.
type Output struct {
	FromCommit string   `json:"from_commit,omitempty"`
	ToCommit   string   `json:"to_commit,omitempty"`
	Safe       bool     `json:"safe"`
	Changes    []Change `json:"changes"`
}

// HasUnsafe returns true if any change has an unsafe verdict.
func (o Output) HasUnsafe() bool {
	for _, c := range o.Changes {
		if c.Verdict.IsUnsafe() {
			return true
		}
	}
	return false
}

// OneInput is the JSON payload passed to the isolated child worker (--one).
type OneInput struct {
	FromDir string   `json:"from_dir"`
	ToDir   string   `json:"to_dir"`
	PkgName string   `json:"pkg_name"`
	Fields  []string `json:"fields,omitempty"`
}

// OneOutput is the JSON payload returned by the isolated child worker (--one).
type OneOutput struct {
	Changes []Change `json:"changes"`
}

// Run compares CUE constraints between two directories or git revisions.
func Run(in Input) (Output, error) {
	dir := in.Dir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return Output{}, err
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return Output{}, err
	}

	var fromDir, toDir string
	var fromCommit, toCommit string
	var cleanups []func()
	defer func() {
		for _, fn := range cleanups {
			fn()
		}
	}()

	if in.FromDir != "" || in.ToDir != "" {
		if in.FromDir == "" || in.ToDir == "" {
			return Output{}, fmt.Errorf("both --from-dir and --to-dir are required")
		}
		fromDir, err = filepath.Abs(in.FromDir)
		if err != nil {
			return Output{}, err
		}
		toDir, err = filepath.Abs(in.ToDir)
		if err != nil {
			return Output{}, err
		}
	} else {
		if in.FromRef == "" {
			return Output{}, fmt.Errorf("either --from <git-ref> or --from-dir/--to-dir is required")
		}
		var cleanup func()
		fromDir, fromCommit, cleanup, err = materializeRef(dir, in.FromRef)
		if err != nil {
			return Output{}, fmt.Errorf("materializing --from %q: %w", in.FromRef, err)
		}
		cleanups = append(cleanups, cleanup)

		if in.ToRef != "" {
			toDir, toCommit, cleanup, err = materializeRef(dir, in.ToRef)
			if err != nil {
				return Output{}, fmt.Errorf("materializing --to %q: %w", in.ToRef, err)
			}
			cleanups = append(cleanups, cleanup)
		} else {
			toDir = dir
		}
	}

	patterns := in.Patterns
	if len(patterns) == 0 {
		patterns = []string{"."}
	}

	fromPkgs, err := listPackageDirs(fromDir, patterns)
	if err != nil {
		return Output{}, fmt.Errorf("listing baseline packages: %w", err)
	}
	toPkgs, err := listPackageDirs(toDir, patterns)
	if err != nil {
		return Output{}, fmt.Errorf("listing target packages: %w", err)
	}

	allRelSet := make(map[string]struct{})
	for rel := range fromPkgs {
		allRelSet[rel] = struct{}{}
	}
	for rel := range toPkgs {
		allRelSet[rel] = struct{}{}
	}
	allRels := make([]string, 0, len(allRelSet))
	for rel := range allRelSet {
		allRels = append(allRels, rel)
	}
	sort.Strings(allRels)

	var changes []Change
	for _, rel := range allRels {
		fPkg, hasFrom := fromPkgs[rel]
		tPkg, hasTo := toPkgs[rel]

		pkgLabel := fPkg.importPath
		if pkgLabel == "" {
			pkgLabel = tPkg.importPath
		}
		if pkgLabel == "" {
			pkgLabel = rel
		}

		if hasFrom && !hasTo {
			changes = append(changes, Change{
				Package: pkgLabel,
				Path:    ".",
				Verdict: VerdictRemoved,
				Reason:  "package removed",
			})
			continue
		}
		if !hasFrom && hasTo {
			changes = append(changes, Change{
				Package: pkgLabel,
				Path:    ".",
				Verdict: VerdictAdded,
			})
			continue
		}

		var fields []string
		if len(in.RuleGlobs) > 0 {
			fields, err = collectRuleFields(fPkg.dir, tPkg.dir, in.RuleGlobs)
			if err != nil {
				return Output{}, err
			}
			if len(fields) == 0 {
				continue
			}
		}

		var pkgChanges []Change
		if in.Isolate {
			pkgChanges = runIsolated(OneInput{
				FromDir: fPkg.dir,
				ToDir:   tPkg.dir,
				PkgName: pkgLabel,
				Fields:  fields,
			})
		} else {
			pkgChanges = ComparePackage(OneInput{
				FromDir: fPkg.dir,
				ToDir:   tPkg.dir,
				PkgName: pkgLabel,
				Fields:  fields,
			})
		}
		changes = append(changes, pkgChanges...)
	}

	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Package != changes[j].Package {
			return changes[i].Package < changes[j].Package
		}
		return changes[i].Path < changes[j].Path
	})

	out := Output{
		FromCommit: fromCommit,
		ToCommit:   toCommit,
		Changes:    changes,
	}
	out.Safe = !out.HasUnsafe()
	return out, nil
}

// ComparePackage loads and compares top-level CUE constraints in a single package pair.
func ComparePackage(in OneInput) []Change {
	fromVal, err := buildDir(in.FromDir)
	if err != nil {
		return []Change{{
			Package: in.PkgName,
			Path:    ".",
			Verdict: VerdictUnknown,
			Reason:  capReason(fmt.Sprintf("baseline build failed: %v", err)),
		}}
	}
	toVal, err := buildDir(in.ToDir)
	if err != nil {
		return []Change{{
			Package: in.PkgName,
			Path:    ".",
			Verdict: VerdictUnknown,
			Reason:  capReason(fmt.Sprintf("target build failed: %v", err)),
		}}
	}
	return CompareValues(in.PkgName, fromVal, toVal, in.Fields)
}

// CompareValues compares top-level non-hidden fields and definitions between oldVal and newVal.
func CompareValues(pkgName string, oldVal, newVal cue.Value, onlyFields []string) []Change {
	oldFields := visibleTopFields(oldVal)
	newFields := visibleTopFields(newVal)

	var keys []string
	if len(onlyFields) > 0 {
		keys = append(keys, onlyFields...)
	} else {
		seen := make(map[string]struct{}, len(oldFields)+len(newFields))
		for k := range oldFields {
			seen[k] = struct{}{}
		}
		for k := range newFields {
			seen[k] = struct{}{}
		}
		for k := range seen {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	changes := make([]Change, 0, len(keys))
	for _, k := range keys {
		ov, hasOld := oldFields[k]
		nv, hasNew := newFields[k]
		switch {
		case !hasOld && !hasNew:
			continue
		case !hasOld && hasNew:
			changes = append(changes, Change{Package: pkgName, Path: k, Verdict: VerdictAdded})
		case hasOld && !hasNew:
			changes = append(changes, Change{Package: pkgName, Path: k, Verdict: VerdictRemoved})
		default:
			v := classifySubsumption(ov, nv)
			changes = append(changes, Change{Package: pkgName, Path: k, Verdict: v})
		}
	}
	return changes
}

func classifySubsumption(oldV, newV cue.Value) Verdict {
	oldSubNew := oldV.Subsume(newV, cue.Raw(), cue.Schema()) == nil
	newSubOld := newV.Subsume(oldV, cue.Raw(), cue.Schema()) == nil
	switch {
	case oldSubNew && newSubOld:
		return VerdictEqual
	case oldSubNew && !newSubOld:
		return VerdictStricter
	case !oldSubNew && newSubOld:
		return VerdictLooser
	default:
		return VerdictIncomparable
	}
}

func visibleTopFields(v cue.Value) map[string]cue.Value {
	res := make(map[string]cue.Value)
	iter, err := v.Fields(cue.Definitions(true), cue.Optional(true))
	if err != nil {
		return res
	}
	for iter.Next() {
		sel := iter.Selector()
		if sel.Type().IsHidden() {
			continue
		}
		res[sel.String()] = iter.Value()
	}
	return res
}

func buildDir(dir string) (cue.Value, error) {
	insts := load.Instances([]string{"."}, &load.Config{Dir: dir})
	if len(insts) == 0 {
		return cue.Value{}, fmt.Errorf("no CUE package in %s", dir)
	}
	if insts[0].Err != nil {
		return cue.Value{}, insts[0].Err
	}
	ctx := cuecontext.New()
	v := ctx.BuildInstance(insts[0])
	if err := v.Err(); err != nil {
		return cue.Value{}, err
	}
	return v, nil
}

type pkgEntry struct {
	dir        string
	importPath string
}

func listPackageDirs(root string, patterns []string) (map[string]pkgEntry, error) {
	insts := load.Instances(patterns, &load.Config{Dir: root})
	out := make(map[string]pkgEntry)
	for _, inst := range insts {
		if inst == nil || inst.Dir == "" {
			continue
		}
		rel, err := filepath.Rel(root, inst.Dir)
		if err != nil {
			rel = inst.Dir
		}
		rel = filepath.ToSlash(rel)
		out[rel] = pkgEntry{
			dir:        inst.Dir,
			importPath: uri.CleanImportPath(inst.ImportPath),
		}
	}
	return out, nil
}

// runIsolated spawns the current binary in hidden `subsume --one` mode so any
// unrecoverable CUE evaluator stack overflow on recursive definitions is contained
// and reported as VerdictUnknown.
func runIsolated(in OneInput) []Change {
	exe, err := os.Executable()
	if err != nil {
		return ComparePackage(in)
	}
	payload, err := json.Marshal(in)
	if err != nil {
		return []Change{{Package: in.PkgName, Path: ".", Verdict: VerdictUnknown, Reason: capReason(err.Error())}}
	}

	cmd := exec.Command(exe, "subsume", "--one")
	cmd.Stdin = bytes.NewReader(payload)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		reason := extractFatalLine(stderr.String())
		if reason == "" {
			reason = err.Error()
		}
		return []Change{{
			Package: in.PkgName,
			Path:    ".",
			Verdict: VerdictUnknown,
			Reason:  capReason(reason),
		}}
	}

	var out OneOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return []Change{{
			Package: in.PkgName,
			Path:    ".",
			Verdict: VerdictUnknown,
			Reason:  capReason(fmt.Sprintf("invalid worker output: %v", err)),
		}}
	}
	return out.Changes
}

func extractFatalLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(line, "fatal error:") || strings.Contains(line, "panic:") {
			return strings.TrimSpace(line)
		}
	}
	return strings.TrimSpace(s)
}

func capReason(s string) string {
	const maxLen = 512
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

// collectRuleFields parses only files matching ruleGlobs (without building) and
// extracts top-level non-hidden field labels from both directories.
func collectRuleFields(fromDir, toDir string, globs []string) ([]string, error) {
	labels := make(map[string]struct{})
	for _, d := range []string{fromDir, toDir} {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".cue") {
				continue
			}
			if !matchesAnyGlob(e.Name(), globs) {
				continue
			}
			f, err := parser.ParseFile(filepath.Join(d, e.Name()), nil)
			if err != nil {
				return nil, err
			}
			collectTopLabels(f.Decls, labels)
		}
	}
	out := make([]string, 0, len(labels))
	for k := range labels {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

func matchesAnyGlob(name string, globs []string) bool {
	for _, g := range globs {
		if ok, _ := filepath.Match(g, name); ok {
			return true
		}
	}
	return false
}

func collectTopLabels(decls []ast.Decl, out map[string]struct{}) {
	for _, d := range decls {
		switch n := d.(type) {
		case *ast.Field:
			if name, ok := staticLabelName(n.Label); ok && !strings.HasPrefix(name, "_") {
				out[name] = struct{}{}
			}
		case *ast.EmbedDecl:
			if st, ok := n.Expr.(*ast.StructLit); ok {
				collectTopLabels(st.Elts, out)
			}
		}
	}
}

func staticLabelName(l ast.Label) (string, bool) {
	if alias, ok := l.(*ast.Alias); ok {
		if inner, ok := alias.Expr.(ast.Label); ok {
			l = inner
		}
	}
	switch x := l.(type) {
	case *ast.Ident:
		return x.Name, true
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			if s, err := strconv.Unquote(x.Value); err == nil {
				return s, true
			}
		}
		return strings.Trim(x.Value, `"`), true
	default:
		return "", false
	}
}
