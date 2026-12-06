package explain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExplainReportsConflictWithConjuncts(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cue.mod", "module.cue"), []byte("module: \"example.com/conflict\"\nlanguage: { version: \"v0.13.0\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	spec := `package envelope

intent: functions: findUser: {
	async: true
}
`
	obs := `package envelope

observation: functions: findUser: {
	async: false
}
`
	rules := `package envelope

conforms: intent & observation
`
	for name, content := range map[string]string{
		"spec.cue":        spec,
		"extract.gen.cue": obs,
		"rules.cue":       rules,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	out, err := Run(Input{Dir: dir})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if out.OK {
		t.Fatalf("expected validation failure, got OK")
	}
	if len(out.Failures) == 0 {
		t.Fatalf("expected at least 1 failure")
	}
	f := out.Failures[0]
	if !strings.Contains(f.Path, "conforms.functions.findUser.async") {
		t.Errorf("expected failing path conforms.functions.findUser.async, got %q", f.Path)
	}
	if len(f.Positions) < 2 {
		t.Errorf("expected both conflicting positions (spec.cue and extract.gen.cue), got %+v", f.Positions)
	}
}

func TestExplainCleanPackage(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cue.mod", "module.cue"), []byte("module: \"example.com/ok\"\nlanguage: { version: \"v0.13.0\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.cue"), []byte("package ok\na: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := Run(Input{Dir: dir})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !out.OK || len(out.Failures) != 0 {
		t.Fatalf("expected clean output, got %+v", out)
	}
}
