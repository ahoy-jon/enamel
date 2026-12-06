package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLintFSChecksAndFailures(t *testing.T) {
	root := t.TempDir()
	pkgDir := filepath.Join(root, "membrane")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "migrations"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.env"), []byte("BAD=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "migrations", "001_init.sql"), []byte("SELECT 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "migrations", "002_extra.sql"), []byte("SELECT 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cueSrc := `package membrane

fs: {
	mustExist: ["README.md", "MISSING.md"]
	mustNotExist: ["secret.env", "clean.tmp"]
	globsMatch: ["migrations/*.sql", "does-not-exist/**/*.cue"]
	closedDirs: {
		migrations: {
			ext: ".sql"
			declared: ["001_init.sql", "003_missing.sql"]
		}
	}
}
`
	if err := os.WriteFile(filepath.Join(pkgDir, "fs.cue"), []byte(cueSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := Run(Input{
		PackageDir: pkgDir,
		Expr:       "fs",
		Root:       root,
		FilesMode:  "walk",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !rep.HasErrors() {
		t.Fatalf("expected errors, got clean report")
	}

	counts := map[string]int{}
	for _, f := range rep.Findings {
		counts[f.Rule]++
	}
	if counts[RuleMustExist] != 1 {
		t.Errorf("expected 1 mustExist failure, got %d (%+v)", counts[RuleMustExist], rep.Findings)
	}
	if counts[RuleMustNotExist] != 1 {
		t.Errorf("expected 1 mustNotExist failure, got %d (%+v)", counts[RuleMustNotExist], rep.Findings)
	}
	if counts[RuleGlobNoMatch] != 1 {
		t.Errorf("expected 1 glob failure, got %d (%+v)", counts[RuleGlobNoMatch], rep.Findings)
	}
	if counts[RuleClosedDir] != 2 {
		t.Errorf("expected 2 closedDir failures (1 extra + 1 missing), got %d (%+v)", counts[RuleClosedDir], rep.Findings)
	}
}

func TestLintFSRejectsPathTraversal(t *testing.T) {
	root := t.TempDir()
	pkgDir := filepath.Join(root, "membrane")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cueSrc := `package membrane
mustExist: ["../escape.txt"]
`
	if err := os.WriteFile(filepath.Join(pkgDir, "fs.cue"), []byte(cueSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := Run(Input{
		PackageDir: pkgDir,
		Root:       root,
		FilesMode:  "walk",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if len(rep.Findings) != 1 || rep.Findings[0].Rule != RuleUnsafePath {
		t.Fatalf("expected unsafe path finding, got %+v", rep.Findings)
	}
}
