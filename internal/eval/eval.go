package eval

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/build"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/mod/modfile"

	"github.com/ahoy-jon/enamel/internal/uri"
)

// Input configures a single cue:// URI evaluation.
type Input struct {
	URI string
	Dir string // Working directory used to locate cue.mod (defaults to cwd).
}

// Output holds the resolved and formatted CUE value for a URI.
type Output struct {
	URI  string `json:"uri"`
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
	Col  int    `json:"col,omitempty"`
	CUE  string `json:"cue"`
}

// Run resolves a cue:// URI and formats the target value as CUE source.
func Run(in Input) (Output, error) {
	parsed, err := uri.Parse(in.URI)
	if err != nil {
		return Output{}, err
	}

	dir := in.Dir
	if dir == "" {
		dir, err = os.Getwd()
		if err != nil {
			return Output{}, err
		}
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return Output{}, err
	}

	inst, err := loadInstance(dir, parsed.ImportPath)
	if err != nil {
		return Output{}, err
	}

	ctx := cuecontext.New()
	val := ctx.BuildInstance(inst)

	target := val
	if len(parsed.Hops) > 0 {
		target = val.LookupPath(parsed.ToCuePath(inst.ImportPath))
	}
	if !target.Exists() {
		return Output{}, fmt.Errorf("path %q not found in %s", parsed.FieldPath(), parsed.ImportPath)
	}
	if err := target.Err(); err != nil {
		return Output{}, fmt.Errorf("evaluating %s: %w", parsed.String(), err)
	}

	rendered, err := FormatValue(target)
	if err != nil {
		return Output{}, fmt.Errorf("formatting %s: %w", parsed.String(), err)
	}

	out := Output{
		URI: parsed.String(),
		CUE: rendered,
	}
	if pos := target.Pos(); pos.IsValid() {
		if abs, err := filepath.Abs(pos.Filename()); err == nil {
			out.File = abs
		} else {
			out.File = pos.Filename()
		}
		out.Line = pos.Line()
		out.Col = pos.Column()
	}
	return out, nil
}

// FormatValue renders a CUE value to formatted CUE source.
// Schemas (non-concrete values) retain optional fields; concrete values drop unset optionals.
func FormatValue(v cue.Value) (string, error) {
	keepOptionals := v.Validate(cue.Concrete(true)) != nil
	node := v.Syntax(
		cue.Final(),
		cue.Definitions(true),
		cue.Optional(keepOptionals),
		cue.Concrete(false),
		cue.Hidden(false),
		cue.Attributes(true),
		cue.Docs(true),
	)
	var file *ast.File
	switch n := node.(type) {
	case *ast.File:
		file = n
	case *ast.StructLit:
		file = &ast.File{Decls: n.Elts}
	case ast.Expr:
		file = &ast.File{Decls: []ast.Decl{&ast.EmbedDecl{Expr: n}}}
	default:
		b, err := format.Node(node, format.Simplify())
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(b), "\n"), nil
	}
	b, err := format.Node(file, format.Simplify())
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\n"), nil
}

// loadInstance resolves importPath either by mapping it into the local cue.mod directory
// (handling packages whose declared name differs from the directory tail) or by loading
// the import path directly.
func loadInstance(startDir, importPath string) (*build.Instance, error) {
	if modRoot, modPath, ok := findModule(startDir); ok {
		cleanMod := uri.CleanImportPath(modPath)
		if importPath == cleanMod || strings.HasPrefix(importPath, cleanMod+"/") {
			rel := strings.TrimPrefix(importPath, cleanMod)
			rel = strings.TrimPrefix(rel, "/")
			pkgDir := filepath.Join(modRoot, filepath.FromSlash(rel))
			if info, err := os.Stat(pkgDir); err == nil && info.IsDir() {
				insts := load.Instances([]string{"."}, &load.Config{
					Dir:        pkgDir,
					ModuleRoot: modRoot,
				})
				if inst := preferUsable(insts); inst != nil {
					return inst, nil
				}
			}
		}
	}

	insts := load.Instances([]string{importPath}, &load.Config{Dir: startDir})
	if inst := preferUsable(insts); inst != nil {
		return inst, nil
	}
	if len(insts) > 0 && insts[0].Err != nil {
		return nil, fmt.Errorf("loading %s: %w", importPath, insts[0].Err)
	}
	return nil, fmt.Errorf("loading %s: %w", importPath, errors.New("no CUE instances found"))
}

// preferUsable returns the first loaded instance that has parsed files, even if
// inst.Err is non-nil (for example due to an unrelated broken transitive import).
func preferUsable(insts []*build.Instance) *build.Instance {
	for _, inst := range insts {
		if inst != nil && len(inst.Files) > 0 {
			return inst
		}
	}
	for _, inst := range insts {
		if inst != nil && inst.Err == nil {
			return inst
		}
	}
	return nil
}

// findModule walks upward from startDir looking for cue.mod/module.cue.
func findModule(startDir string) (modRoot, modPath string, ok bool) {
	dir := startDir
	for {
		modFilePath := filepath.Join(dir, "cue.mod", "module.cue")
		data, err := os.ReadFile(modFilePath)
		if err == nil {
			mf, err := modfile.Parse(data, modFilePath)
			if err == nil && mf.Module != "" {
				return dir, mf.Module, true
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", false
		}
		dir = parent
	}
}
