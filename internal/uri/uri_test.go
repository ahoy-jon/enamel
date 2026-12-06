package uri

import (
	"testing"

	"cuelang.org/go/cue/cuecontext"
)

func TestParseAndRoundTrip(t *testing.T) {
	cases := []struct {
		raw        string
		wantImport string
		wantField  string
		wantCanon  string
		canonical  bool
	}{
		{
			raw:        "cue://example.com/enamel/typescript-lsp-cue/intent.functions.findUser",
			wantImport: "example.com/enamel/typescript-lsp-cue",
			wantField:  "intent.functions.findUser",
			wantCanon:  "cue://example.com/enamel/typescript-lsp-cue/intent.functions.findUser",
			canonical:  true,
		},
		{
			raw:        `cue://example.com/enamel/typescript-lsp-cue/architecture.allowedImports."src/domain/user.ts".0`,
			wantImport: "example.com/enamel/typescript-lsp-cue",
			wantField:  `architecture.allowedImports."src/domain/user.ts".0`,
			wantCanon:  `cue://example.com/enamel/typescript-lsp-cue/architecture.allowedImports."src/domain/user.ts".0`,
			canonical:  true,
		},
		{
			raw:        "cue://example.com/pkg/#Function.parameters",
			wantImport: "example.com/pkg",
			wantField:  "#Function.parameters",
			wantCanon:  "cue://example.com/pkg/#Function.parameters",
			canonical:  true,
		},
		{
			raw:        "cue://example.com/pkg/",
			wantImport: "example.com/pkg",
			wantField:  "",
			wantCanon:  "cue://example.com/pkg/",
			canonical:  true,
		},
		{
			raw:        `cue://example.com/pkg@v0:envelope/"intent".functions`,
			wantImport: "example.com/pkg",
			wantField:  "intent.functions",
			wantCanon:  "cue://example.com/pkg/intent.functions",
			canonical:  false,
		},
	}

	for _, tc := range cases {
		u, err := Parse(tc.raw)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", tc.raw, err)
		}
		if u.ImportPath != tc.wantImport {
			t.Errorf("Parse(%q).ImportPath = %q, want %q", tc.raw, u.ImportPath, tc.wantImport)
		}
		if u.FieldPath() != tc.wantField {
			t.Errorf("Parse(%q).FieldPath() = %q, want %q", tc.raw, u.FieldPath(), tc.wantField)
		}
		if u.String() != tc.wantCanon {
			t.Errorf("Parse(%q).String() = %q, want %q", tc.raw, u.String(), tc.wantCanon)
		}
		if IsCanonical(tc.raw) != tc.canonical {
			t.Errorf("IsCanonical(%q) = %v, want %v", tc.raw, IsCanonical(tc.raw), tc.canonical)
		}
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	bad := []string{
		"",
		"http://example.com/pkg/a",
		"cue://",
		"cue://example.com",
		"cue://example.com/pkg/a..b",
		"cue://example.com/pkg/_.foo",
		"cue://example.com/pkg/__.foo",
		`cue://example.com/pkg/"unterminated`,
		"cue://example.com/pkg/has space",
	}
	for _, raw := range bad {
		if _, err := Parse(raw); err == nil {
			t.Errorf("Parse(%q) succeeded, expected error", raw)
		}
	}
}

func TestToCuePathAndFromCuePath(t *testing.T) {
	ctx := cuecontext.New()
	v := ctx.CompileString(`
package demo

#Def: { x: int }
_secret: { key: "ok" }
items: [
	{ "a.b/c": 42 },
]
`)
	if err := v.Err(); err != nil {
		t.Fatal(err)
	}

	// Regular + index + quoted
	u, err := Parse(`cue://example.com/demo/items.0."a.b/c"`)
	if err != nil {
		t.Fatal(err)
	}
	p := u.ToCuePath("_")
	got := v.LookupPath(p)
	if n, err := got.Int64(); err != nil || n != 42 {
		t.Fatalf("lookup items.0.\"a.b/c\" = (%v, %v), want 42", n, err)
	}
	rt := FromCuePath("example.com/demo", got.Path())
	if rt.String() != u.String() {
		t.Errorf("round-trip URI = %q, want %q", rt.String(), u.String())
	}

	// Definition
	defURI, err := Parse("cue://example.com/demo/#Def.x")
	if err != nil {
		t.Fatal(err)
	}
	if !v.LookupPath(defURI.ToCuePath("_")).Exists() {
		t.Fatalf("expected #Def.x to exist")
	}

	// Hidden field
	hidURI, err := Parse("cue://example.com/demo/_secret.key")
	if err != nil {
		t.Fatal(err)
	}
	if s, err := v.LookupPath(hidURI.ToCuePath(":demo")).String(); err != nil || s != "ok" {
		t.Fatalf("lookup _secret.key = (%q, %v), want \"ok\"", s, err)
	}
}
