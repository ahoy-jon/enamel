package bottom

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ahoy-jon/enamel/internal/lint"
)

func TestLintBottomRules(t *testing.T) {
	dir := t.TempDir()

	// File in cue.mod should be skipped
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cue.mod", "ignored.cue"), []byte("a: [_|_]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	src := `package sample

badList: [1, _|_, 3]

fieldCheck: {
	x: int
	ok: x != _|_
}

let computed = 1 + 2
letCheck: computed == _|_

callCheck: len([1, 2]) != _|_
`
	if err := os.WriteFile(filepath.Join(dir, "sample.cue"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	// Non-strict: bottom-in-list is error, compares are warnings
	rep, err := Run(Input{Dir: dir, Strict: false})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if rep.Summary.Checked != 1 {
		t.Fatalf("expected 1 checked file, got %d", rep.Summary.Checked)
	}
	if rep.Summary.Errors != 1 || rep.Summary.Warnings != 3 {
		t.Fatalf("expected 1 error and 3 warnings, got %+v\nfindings: %+v", rep.Summary, rep.Findings)
	}

	rules := map[string]int{}
	for _, f := range rep.Findings {
		rules[f.Rule]++
	}
	if rules[RuleBottomInList] != 1 || rules[RuleBottomCompare] != 1 || rules[RuleBottomCompareComputed] != 2 {
		t.Errorf("unexpected rule counts: %+v", rules)
	}

	// Strict: all 4 findings are errors
	strictRep, err := Run(Input{Dir: dir, Strict: true})
	if err != nil {
		t.Fatalf("Run strict failed: %v", err)
	}
	if strictRep.Summary.Errors != 4 || strictRep.Summary.Warnings != 0 {
		t.Errorf("expected 4 errors in strict mode, got %+v", strictRep.Summary)
	}
}

func TestLintBottomParseErrorContinues(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.cue"), []byte("package p\na: {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "also.cue"), []byte("package p\nb: [_|_]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := Run(Input{Dir: dir})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if rep.Summary.Checked != 2 || !rep.HasErrors() {
		t.Fatalf("expected 2 checked files with errors, got %+v", rep.Summary)
	}
	hasParse := false
	hasList := false
	for _, f := range rep.Findings {
		if f.Rule == RuleParseError && f.Severity == lint.SeverityError {
			hasParse = true
		}
		if f.Rule == RuleBottomInList {
			hasList = true
		}
	}
	if !hasParse || !hasList {
		t.Errorf("expected both parse-error and bottom-in-list findings, got %+v", rep.Findings)
	}
}
