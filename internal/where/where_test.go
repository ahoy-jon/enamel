package where

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWhereMultipleConjunctsAndFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cue.mod", "module.cue"), []byte("module: \"example.com/where\"\nlanguage: { version: \"v0.13.0\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := `package demo

#Spec: {
	timeout: int | *30
	retries: int
}

service: #Spec & {
	retries: >0
}
`
	b := `package demo

service: {
	retries: 3
}
`
	if err := os.WriteFile(filepath.Join(dir, "a.cue"), []byte(a), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.cue"), []byte(b), 0o644); err != nil {
		t.Fatal(err)
	}

	// Explicit conjuncts across two files
	out, err := Run(Input{Path: "service.retries", Dir: dir})
	if err != nil {
		t.Fatalf("Run(service.retries) failed: %v", err)
	}
	if len(out.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(out.Matches))
	}
	m := out.Matches[0]
	if m.Fallback {
		t.Errorf("expected explicit conjuncts, got fallback")
	}
	if len(m.Conjuncts) != 2 {
		t.Fatalf("expected 2 conjunct sites, got %d: %+v", len(m.Conjuncts), m.Conjuncts)
	}
	if m.Conjuncts[0].File != "a.cue" || m.Conjuncts[1].File != "b.cue" {
		t.Errorf("unexpected conjunct files: %+v", m.Conjuncts)
	}

	// Schema-default fallback (timeout is not authored under service directly)
	fbOut, err := Run(Input{Path: "service.timeout", Dir: dir})
	if err != nil {
		t.Fatalf("Run(service.timeout) failed: %v", err)
	}
	if len(fbOut.Matches) != 1 || !fbOut.Matches[0].Fallback {
		t.Fatalf("expected fallback match for schema default, got %+v", fbOut.Matches)
	}
	if len(fbOut.Matches[0].Conjuncts) != 1 || fbOut.Matches[0].Conjuncts[0].File != "a.cue" {
		t.Errorf("unexpected fallback site: %+v", fbOut.Matches[0].Conjuncts)
	}
}
