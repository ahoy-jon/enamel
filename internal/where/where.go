package where

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/cue/token"

	"github.com/ahoy-jon/enamel/internal/eval"
	"github.com/ahoy-jon/enamel/internal/uri"
)

// Site is a source location where a conjunct for a path is authored.
type Site struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

// Match records the resolved value and conjunct sites for one CUE instance.
type Match struct {
	Instance  string `json:"instance,omitempty"`
	URI       string `json:"uri,omitempty"`
	Value     string `json:"value,omitempty"`
	Conjuncts []Site `json:"conjuncts"`
	Fallback  bool   `json:"fallback,omitempty"`
}

// Input configures a conjunct provenance lookup.
type Input struct {
	Path     string
	Dir      string
	Patterns []string
}

// Output is the structured result of a where lookup.
type Output struct {
	Path    string  `json:"path"`
	Matches []Match `json:"matches"`
}

// Run resolves Path in the loaded CUE instances and collects all explicit conjunct sites.
// When no explicit AST site exists (for example a schema default), it falls back to
// the evaluator's position and sets Match.Fallback = true.
func Run(in Input) (Output, error) {
	hops, err := uri.ParseHops(in.Path)
	if err != nil {
		return Output{}, fmt.Errorf("parsing path %q: %w", in.Path, err)
	}
	if len(hops) == 0 {
		return Output{}, fmt.Errorf("empty path")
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

	patterns := in.Patterns
	if len(patterns) == 0 {
		patterns = []string{"."}
	}

	insts := load.Instances(patterns, &load.Config{Dir: dir})
	if len(insts) == 0 {
		return Output{}, fmt.Errorf("no CUE instances found for %v", patterns)
	}

	ctx := cuecontext.New()
	var matches []Match

	for _, inst := range insts {
		if inst == nil {
			continue
		}
		if inst.Err != nil && len(inst.Files) == 0 {
			return Output{}, fmt.Errorf("loading %s: %w", inst.ImportPath, inst.Err)
		}

		val := ctx.BuildInstance(inst)
		target := val.LookupPath(uri.HopsToCuePath(hops, inst.ImportPath))
		if !target.Exists() {
			continue
		}

		sites := WhereAll(inst.Files, hops, dir)
		fallback := false
		if len(sites) == 0 {
			if pos := target.Pos(); pos.IsValid() {
				sites = []Site{siteFromPos(pos, dir)}
				fallback = true
			}
		}

		rendered := ""
		if target.Err() == nil {
			if s, err := eval.FormatValue(target); err == nil {
				rendered = s
			}
		}

		cleanPkg := uri.CleanImportPath(inst.ImportPath)
		targetURI := ""
		if cleanPkg != "" {
			targetURI = (uri.URI{ImportPath: cleanPkg, Hops: hops}).String()
		}

		matches = append(matches, Match{
			Instance:  cleanPkg,
			URI:       targetURI,
			Value:     rendered,
			Conjuncts: sites,
			Fallback:  fallback,
		})
	}

	if len(matches) == 0 {
		return Output{}, fmt.Errorf("path %q not found", in.Path)
	}

	return Output{
		Path:    in.Path,
		Matches: matches,
	}, nil
}

// WhereAll walks all AST files and returns every explicit conjunct site matching hops.
func WhereAll(files []*ast.File, hops []uri.Hop, baseDir string) []Site {
	if len(hops) == 0 {
		return nil
	}
	seen := make(map[Site]struct{})
	var sites []Site

	record := func(pos token.Pos) {
		if !pos.IsValid() {
			return
		}
		s := siteFromPos(pos, baseDir)
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			sites = append(sites, s)
		}
	}

	for _, f := range files {
		if f == nil {
			continue
		}
		walkDecls(f.Decls, hops, record)
	}

	sort.Slice(sites, func(i, j int) bool {
		if sites[i].File != sites[j].File {
			return sites[i].File < sites[j].File
		}
		if sites[i].Line != sites[j].Line {
			return sites[i].Line < sites[j].Line
		}
		return sites[i].Col < sites[j].Col
	})
	return sites
}

func walkDecls(decls []ast.Decl, hops []uri.Hop, record func(token.Pos)) {
	for _, d := range decls {
		switch n := d.(type) {
		case *ast.Field:
			if labelMatches(n.Label, hops[0]) {
				if len(hops) == 1 {
					record(n.Pos())
				} else {
					walkExpr(n.Value, hops[1:], record)
				}
			}
		case *ast.EmbedDecl:
			walkExpr(n.Expr, hops, record)
		case *ast.Comprehension:
			if st, ok := n.Value.(*ast.StructLit); ok {
				walkDecls(st.Elts, hops, record)
			}
		}
	}
}

func walkExpr(expr ast.Expr, hops []uri.Hop, record func(token.Pos)) {
	if expr == nil || len(hops) == 0 {
		return
	}
	switch e := expr.(type) {
	case *ast.StructLit:
		walkDecls(e.Elts, hops, record)
	case *ast.BinaryExpr:
		walkExpr(e.X, hops, record)
		walkExpr(e.Y, hops, record)
	case *ast.ParenExpr:
		walkExpr(e.X, hops, record)
	case *ast.UnaryExpr:
		walkExpr(e.X, hops, record)
	case *ast.ListLit:
		if hops[0].Kind == uri.HopIndex && hops[0].Index >= 0 && hops[0].Index < len(e.Elts) {
			elt := e.Elts[hops[0].Index]
			if len(hops) == 1 {
				record(elt.Pos())
			} else {
				walkExpr(elt, hops[1:], record)
			}
		}
	}
}

func labelMatches(label ast.Label, hop uri.Hop) bool {
	if alias, ok := label.(*ast.Alias); ok {
		if l, ok := alias.Expr.(ast.Label); ok {
			label = l
		}
	}
	switch l := label.(type) {
	case *ast.Ident:
		return l.Name == hop.Name
	case *ast.BasicLit:
		if l.Kind == token.STRING {
			unquoted, err := strconv.Unquote(l.Value)
			if err == nil {
				return unquoted == hop.Name
			}
		}
		return strings.Trim(l.Value, `"`) == hop.Name
	case *ast.ListLit:
		// Pattern constraint such as [string]: ... matches any non-definition hop.
		return !strings.HasPrefix(hop.Name, "#") && !strings.HasPrefix(hop.Name, "_#")
	default:
		return false
	}
}

func siteFromPos(pos token.Pos, baseDir string) Site {
	file := pos.Filename()
	if baseDir != "" && file != "" {
		if rel, err := filepath.Rel(baseDir, file); err == nil && !strings.HasPrefix(rel, "..") {
			file = filepath.ToSlash(rel)
		}
	}
	return Site{
		File: file,
		Line: pos.Line(),
		Col:  pos.Column(),
	}
}
