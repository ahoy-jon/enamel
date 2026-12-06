package extract

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func initTestRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(cleanGitEnv(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "obs.gen.cue"), []byte("package demo\nval: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `generators: {
	stable: {
		description: "emits identical observation"
		run: "printf 'package demo\\nval: 1\\n' > obs.gen.cue"
	}
	drifting: {
		description: "mutates observation"
		run: "printf 'package demo\\nval: 2\\n' > obs.gen.cue"
	}
}
`
	if err := os.WriteFile(filepath.Join(repo, "enamel.cue"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-q", "-m", "initial")
	return repo
}

func TestExtractListAndCheckCleanWithPreExistingDirtyFile(t *testing.T) {
	repo := initTestRepo(t)
	cfgPath := filepath.Join(repo, "enamel.cue")

	// List
	listOut, err := Run(Input{ConfigPath: cfgPath, List: true})
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(listOut.Generators) != 2 || listOut.Generators[0].Name != "drifting" || listOut.Generators[1].Name != "stable" {
		t.Fatalf("unexpected list output: %+v", listOut.Generators)
	}

	// Pre-existing dirty file should not cause false drift on a clean generator
	if err := os.WriteFile(filepath.Join(repo, "notes.tmp"), []byte("wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := Run(Input{
		ConfigPath: cfgPath,
		Names:      []string{"stable"},
		Check:      true,
	})
	if err != nil {
		t.Fatalf("expected clean check, got err: %v (out=%+v)", err, out)
	}
	if len(out.Generators) != 1 || out.Generators[0].Status != "clean" {
		t.Fatalf("expected clean generator result, got %+v", out.Generators)
	}
}

func TestExtractCheckDetectsDrift(t *testing.T) {
	repo := initTestRepo(t)
	cfgPath := filepath.Join(repo, "enamel.cue")

	out, err := Run(Input{
		ConfigPath: cfgPath,
		Names:      []string{"drifting"},
		Check:      true,
	})
	if !errors.Is(err, ErrDrift) {
		t.Fatalf("expected ErrDrift, got %v", err)
	}
	if len(out.Generators) != 1 || out.Generators[0].Status != "drift" {
		t.Fatalf("expected drift result, got %+v", out.Generators)
	}
	if len(out.Generators[0].Changed) != 1 || out.Generators[0].Changed[0] != "obs.gen.cue" {
		t.Errorf("expected obs.gen.cue in changed list, got %+v", out.Generators[0].Changed)
	}
}

func TestExtractUnknownGenerator(t *testing.T) {
	repo := initTestRepo(t)
	cfgPath := filepath.Join(repo, "enamel.cue")

	if _, err := Run(Input{ConfigPath: cfgPath, Names: []string{"nope"}}); err == nil {
		t.Fatalf("expected error for unknown generator")
	}
}
