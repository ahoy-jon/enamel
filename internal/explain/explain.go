package explain

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/load"

	"github.com/ahoy-jon/enamel/internal/uri"
	"github.com/ahoy-jon/enamel/internal/where"
)

// Input configures validation and failure explanation.
type Input struct {
	Dir      string
	Patterns []string
}

// Failure describes a single validation error enriched with conjunct provenance.
type Failure struct {
	Instance  string       `json:"instance,omitempty"`
	Path      string       `json:"path,omitempty"`
	URI       string       `json:"uri,omitempty"`
	Message   string       `json:"message"`
	Positions []where.Site `json:"positions,omitempty"`
	Conjuncts []where.Site `json:"conjuncts,omitempty"`
}

// Output holds the validation result and any structured failures.
type Output struct {
	OK       bool      `json:"ok"`
	Failures []Failure `json:"failures,omitempty"`
}

// Run validates the selected CUE instances and explains each failure by linking
// its CUE path back to contributing source conjuncts.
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

	patterns := in.Patterns
	if len(patterns) == 0 {
		patterns = []string{"."}
	}

	insts := load.Instances(patterns, &load.Config{Dir: dir})
	if len(insts) == 0 {
		return Output{}, fmt.Errorf("no CUE instances found for %v", patterns)
	}

	ctx := cuecontext.New()
	var failures []Failure

	for _, inst := range insts {
		if inst == nil {
			continue
		}
		cleanPkg := uri.CleanImportPath(inst.ImportPath)
		if inst.Err != nil {
			failures = append(failures, failuresFromError(inst.Err, cleanPkg, inst.Files, dir)...)
			continue
		}

		val := ctx.BuildInstance(inst)
		if err := val.Validate(cue.All()); err != nil {
			failures = append(failures, failuresFromError(err, cleanPkg, inst.Files, dir)...)
		}
	}

	return Output{
		OK:       len(failures) == 0,
		Failures: failures,
	}, nil
}

func failuresFromError(err error, pkg string, files []*ast.File, baseDir string) []Failure {
	errs := cueerrors.Errors(err)
	if len(errs) == 0 {
		return []Failure{{Instance: pkg, Message: err.Error()}}
	}

	out := make([]Failure, 0, len(errs))
	for _, ce := range errs {
		rawPath := ce.Path()
		dotPath := strings.Join(rawPath, ".")

		var positions []where.Site
		seenPos := make(map[where.Site]struct{})
		for _, pos := range cueerrors.Positions(ce) {
			if !pos.IsValid() {
				continue
			}
			file := pos.Filename()
			if baseDir != "" && file != "" {
				if rel, rerr := filepath.Rel(baseDir, file); rerr == nil && !strings.HasPrefix(rel, "..") {
					file = filepath.ToSlash(rel)
				}
			}
			site := where.Site{File: file, Line: pos.Line(), Col: pos.Column()}
			if _, ok := seenPos[site]; !ok {
				seenPos[site] = struct{}{}
				positions = append(positions, site)
			}
		}

		var conjuncts []where.Site
		var targetURI string
		if dotPath != "" {
			if hops, perr := uri.ParseHops(dotPath); perr == nil && len(hops) > 0 {
				conjuncts = where.WhereAll(files, hops, baseDir)
				if pkg != "" {
					targetURI = (uri.URI{ImportPath: pkg, Hops: hops}).String()
				}
			}
		}

		formatStr, args := ce.Msg()
		msg := fmt.Sprintf(formatStr, args...)

		out = append(out, Failure{
			Instance:  pkg,
			Path:      dotPath,
			URI:       targetURI,
			Message:   msg,
			Positions: positions,
			Conjuncts: conjuncts,
		})
	}
	return out
}
