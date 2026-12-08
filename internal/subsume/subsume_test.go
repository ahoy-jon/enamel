package subsume

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue/cuecontext"
)

func TestCompareValuesAllVerdicts(t *testing.T) {
	ctx := cuecontext.New()
	oldVal := ctx.CompileString(`
#Equal:        int & >0
#Tightened:    int
#Relaxed:      int & >0 & <100
#Incomparable: int & >10
#Removed:      string
_hidden:       int
`)
	newVal := ctx.CompileString(`
#Equal:        int & >0
#Tightened:    int & >0
#Relaxed:      int
#Incomparable: int & <5
#Added:        bool
_hidden:       string
`)

	changes := CompareValues("example.com/demo", oldVal, newVal, nil)
	got := make(map[string]Verdict, len(changes))
	for _, c := range changes {
		got[c.Path] = c.Verdict
	}

	want := map[string]Verdict{
		"#Equal":        VerdictEqual,
		"#Tightened":    VerdictStricter,
		"#Relaxed":      VerdictLooser,
		"#Incomparable": VerdictIncomparable,
		"#Removed":      VerdictRemoved,
		"#Added":        VerdictAdded,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d changes (%+v), want %d (%+v)", len(got), got, len(want), want)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("verdict for %s = %q, want %q", k, got[k], w)
		}
	}
}

func TestCompareValuesClosedness(t *testing.T) {
	ctx := cuecontext.New()
	oldVal := ctx.CompileString(`
unclosed:      close({a: int})
closed:        {a: int}
#OpenedDef:    {a: int}
#AddedOpt:     {a: int}
#AddedReq:     {a: int}
#RequiredOpt:  {a: int, b?: string}
#DroppedOpt:   {a: int, b?: string}
`)
	newVal := ctx.CompileString(`
unclosed:      {a: int}
closed:        close({a: int})
#OpenedDef:    {a: int, ...}
#AddedOpt:     {a: int, b?: string}
#AddedReq:     {a: int, b: string}
#RequiredOpt:  {a: int, b: string}
#DroppedOpt:   {a: int}
`)

	changes := CompareValues("example.com/closed", oldVal, newVal, nil)
	got := make(map[string]Verdict, len(changes))
	for _, c := range changes {
		got[c.Path] = c.Verdict
	}

	want := map[string]Verdict{
		"unclosed":     VerdictLooser,
		"closed":       VerdictStricter,
		"#OpenedDef":   VerdictLooser,
		"#AddedOpt":    VerdictLooser,
		"#AddedReq":    VerdictIncomparable,
		"#RequiredOpt": VerdictStricter,
		"#DroppedOpt":  VerdictStricter,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d changes (%+v), want %d (%+v)", len(got), got, len(want), want)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("verdict for %s = %q, want %q", k, got[k], w)
		}
	}
}

func TestRunGitRefSubsumption(t *testing.T) {
	repo := t.TempDir()
	runCmd := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = repo
		cmd.Env = append(cleanGitEnv(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v failed: %v\n%s", args, err, out)
		}
	}

	runCmd("git", "init", "-q")
	if err := os.MkdirAll(filepath.Join(repo, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "cue.mod", "module.cue"), []byte("module: \"example.com/sub\"\nlanguage: { version: \"v0.13.0\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "rules.cue"), []byte("package sub\n#Port: int & >=1024 & <=65535\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runCmd("git", "add", ".")
	runCmd("git", "commit", "-q", "-m", "initial")

	// Relax constraint in working tree
	if err := os.WriteFile(filepath.Join(repo, "rules.cue"), []byte("package sub\n#Port: int\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := Run(Input{
		Dir:       repo,
		FromRef:   "HEAD",
		RuleGlobs: []string{"*.cue"},
		Isolate:   false,
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if out.Safe {
		t.Fatalf("expected unsafe verdict when constraint relaxed, got Safe=true: %+v", out)
	}
	if len(out.Changes) != 1 || out.Changes[0].Path != "#Port" || out.Changes[0].Verdict != VerdictLooser {
		t.Fatalf("unexpected changes: %+v", out.Changes)
	}
}
