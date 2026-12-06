package extract

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

//go:embed schema.cue
var schemaSource string

// ErrDrift is returned when --check detects generated observation drift.
var ErrDrift = errors.New("generated observations drifted")

// Generator describes a single declarative extraction command.
type Generator struct {
	Description string `json:"description,omitempty"`
	Run         string `json:"run"`
}

// Config is the decoded enamel.cue generator configuration.
type Config struct {
	Generators map[string]Generator `json:"generators"`
}

// Input configures a generator run or freshness check.
type Input struct {
	ConfigPath string    // Path to enamel.cue (defaults to ./enamel.cue).
	Names      []string  // Optional subset of generator names to run.
	Check      bool      // Verify no files were mutated or created by running generators.
	List       bool      // List configured generators without executing them.
	LogWriter  io.Writer // Destination for generator stdout/stderr (defaults to io.Discard).
}

// Result records the outcome of one generator.
type Result struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Run         string   `json:"run"`
	Status      string   `json:"status"` // configured | ok | clean | drift
	DurationMS  int64    `json:"duration_ms,omitempty"`
	Changed     []string `json:"changed,omitempty"`
}

// Output holds the full execution or freshness report.
type Output struct {
	Generators []Result `json:"generators"`
}

// Run executes or checks configured generators. Even when ErrDrift is returned,
// Output is populated so callers can render structured drift details.
func Run(in Input) (Output, error) {
	cfgPath := in.ConfigPath
	if cfgPath == "" {
		cfgPath = "enamel.cue"
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		return Output{}, err
	}
	cfgDir := filepath.Dir(absCfg)

	cfg, err := loadConfig(absCfg)
	if err != nil {
		return Output{}, err
	}

	selected, err := selectGenerators(cfg.Generators, in.Names)
	if err != nil {
		return Output{}, err
	}

	if in.List {
		results := make([]Result, 0, len(selected))
		for _, name := range selected {
			g := cfg.Generators[name]
			results = append(results, Result{
				Name:        name,
				Description: g.Description,
				Run:         g.Run,
				Status:      "configured",
			})
		}
		return Output{Generators: results}, nil
	}

	logW := in.LogWriter
	if logW == nil {
		logW = io.Discard
	}

	var gitRoot string
	if in.Check {
		gitRoot, err = findGitRoot(cfgDir)
		if err != nil {
			return Output{}, fmt.Errorf("--check requires a git repository: %w", err)
		}
	}

	results := make([]Result, 0, len(selected))
	var drifted []string

	for _, name := range selected {
		g := cfg.Generators[name]
		var before map[string]string
		if in.Check {
			before, err = gitDirtySnapshot(gitRoot)
			if err != nil {
				return Output{Generators: results}, fmt.Errorf("snapshotting git state before %q: %w", name, err)
			}
		}

		start := time.Now()
		cmd := exec.Command("sh", "-c", g.Run)
		cmd.Dir = cfgDir
		cmd.Stdout = logW
		cmd.Stderr = logW
		if err := cmd.Run(); err != nil {
			return Output{Generators: results}, fmt.Errorf("generator %q failed: %w", name, err)
		}
		elapsed := time.Since(start).Milliseconds()

		res := Result{
			Name:        name,
			Description: g.Description,
			Run:         g.Run,
			Status:      "ok",
			DurationMS:  elapsed,
		}

		if in.Check {
			after, err := gitDirtySnapshot(gitRoot)
			if err != nil {
				return Output{Generators: results}, fmt.Errorf("snapshotting git state after %q: %w", name, err)
			}
			changed := diffSnapshots(before, after)
			if len(changed) > 0 {
				res.Status = "drift"
				res.Changed = changed
				drifted = append(drifted, name)
			} else {
				res.Status = "clean"
			}
		}

		results = append(results, res)
	}

	out := Output{Generators: results}
	if len(drifted) > 0 {
		return out, fmt.Errorf("%w: %s", ErrDrift, strings.Join(drifted, ", "))
	}
	return out, nil
}

func loadConfig(absPath string) (Config, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return Config{}, fmt.Errorf("reading %s: %w", absPath, err)
	}

	ctx := cuecontext.New()
	schemaFile := ctx.CompileString(schemaSource)
	if err := schemaFile.Err(); err != nil {
		return Config{}, err
	}
	schema := schemaFile.LookupPath(cue.ParsePath("#Config"))

	val := ctx.CompileBytes(data, cue.Filename(absPath))
	if err := val.Err(); err != nil {
		return Config{}, fmt.Errorf("compiling %s: %w", absPath, err)
	}

	unified := schema.Unify(val)
	if err := unified.Validate(cue.Concrete(true)); err != nil {
		return Config{}, fmt.Errorf("validating %s: %w", absPath, err)
	}

	var cfg Config
	if err := unified.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decoding %s: %w", absPath, err)
	}
	return cfg, nil
}

func selectGenerators(all map[string]Generator, requested []string) ([]string, error) {
	configured := make([]string, 0, len(all))
	for name := range all {
		configured = append(configured, name)
	}
	sort.Strings(configured)

	if len(requested) == 0 {
		return configured, nil
	}

	seen := make(map[string]struct{}, len(requested))
	out := make([]string, 0, len(requested))
	for _, name := range requested {
		if _, ok := all[name]; !ok {
			return nil, fmt.Errorf("unknown generator %q (configured: %s)", name, strings.Join(configured, ", "))
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out, nil
}

func cleanGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_DIR=") ||
			strings.HasPrefix(kv, "GIT_WORK_TREE=") ||
			strings.HasPrefix(kv, "GIT_INDEX_FILE=") ||
			strings.HasPrefix(kv, "GIT_COMMON_DIR=") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

func findGitRoot(dir string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir
	cmd.Env = cleanGitEnv()
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// gitDirtySnapshot maps every dirty or untracked repo-relative path to "<status>:<sha256|missing>".
// Diffing before/after snapshots tolerates pre-existing dirty files untouched by a generator.
func gitDirtySnapshot(gitRoot string) (map[string]string, error) {
	cmd := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
	cmd.Dir = gitRoot
	cmd.Env = cleanGitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git status: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}

	snap := make(map[string]string)
	for _, line := range strings.Split(stdout.String(), "\n") {
		if len(line) < 4 {
			continue
		}
		status := line[:2]
		rawPath := strings.TrimSpace(line[3:])
		if idx := strings.Index(rawPath, " -> "); idx >= 0 {
			rawPath = rawPath[idx+4:]
		}
		rawPath = strings.Trim(rawPath, `"`)

		absPath := filepath.Join(gitRoot, filepath.FromSlash(rawPath))
		data, err := os.ReadFile(absPath)
		if err != nil {
			snap[rawPath] = status + ":missing"
			continue
		}
		sum := sha256.Sum256(data)
		snap[rawPath] = status + ":" + hex.EncodeToString(sum[:])
	}
	return snap, nil
}

func diffSnapshots(before, after map[string]string) []string {
	changedSet := make(map[string]struct{})
	for k, v := range after {
		if bv, ok := before[k]; !ok || bv != v {
			changedSet[k] = struct{}{}
		}
	}
	for k := range before {
		if _, ok := after[k]; !ok {
			changedSet[k] = struct{}{}
		}
	}
	changed := make([]string, 0, len(changedSet))
	for k := range changedSet {
		changed = append(changed, k)
	}
	sort.Strings(changed)
	return changed
}
