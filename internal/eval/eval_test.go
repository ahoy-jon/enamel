package eval

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEvalExampleTypeScriptLSP(t *testing.T) {
	exampleDir := filepath.Join("..", "..", "examples", "typescript-lsp-cue")
	if _, err := os.Stat(filepath.Join(exampleDir, "cue.mod", "module.cue")); err != nil {
		t.Skipf("example not found: %v", err)
	}

	out, err := Run(Input{
		URI: "cue://example.com/enamel/typescript-lsp-cue/intent.functions.findUser",
		Dir: exampleDir,
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !strings.Contains(out.CUE, "async: true") {
		t.Errorf("expected async: true in output, got:\n%s", out.CUE)
	}
	if out.Line <= 0 || !strings.HasSuffix(out.File, "spec.cue") {
		t.Errorf("expected source position in spec.cue, got %s:%d", out.File, out.Line)
	}

	// Quoted key containing slashes
	archOut, err := Run(Input{
		URI: `cue://example.com/enamel/typescript-lsp-cue/architecture.allowedImports."src/presentation/greetingHandler.ts"`,
		Dir: exampleDir,
	})
	if err != nil {
		t.Fatalf("Run quoted key failed: %v", err)
	}
	if !strings.Contains(archOut.CUE, "src/application/greetingService.ts") {
		t.Errorf("unexpected architecture output:\n%s", archOut.CUE)
	}
}

func TestEvalSchemaPreservesOptionals(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cue.mod", "module.cue"), []byte("module: \"example.com/test\"\nlanguage: { version: \"v0.13.0\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := `package customname

#Item: {
	name: string
	tag?: string
}

concrete: #Item & {
	name: "alpha"
}
`
	if err := os.WriteFile(filepath.Join(dir, "model.cue"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	// Definition keeps optional fields
	defOut, err := Run(Input{
		URI: "cue://example.com/test/#Item",
		Dir: dir,
	})
	if err != nil {
		t.Fatalf("eval #Item failed: %v", err)
	}
	if !strings.Contains(defOut.CUE, "tag?: string") {
		t.Errorf("expected optional field in schema output, got:\n%s", defOut.CUE)
	}

	// Concrete value drops unset optional fields
	concOut, err := Run(Input{
		URI: "cue://example.com/test/concrete",
		Dir: dir,
	})
	if err != nil {
		t.Fatalf("eval concrete failed: %v", err)
	}
	if strings.Contains(concOut.CUE, "tag") {
		t.Errorf("expected unset optional to be omitted in concrete output, got:\n%s", concOut.CUE)
	}
}
