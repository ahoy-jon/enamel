package subsume

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// Differential tests verifying that Go's real CUE evaluator and enamel's
// classifySubsumption match the lattice and validation laws proved in
// rocq/TripleAdjonction.v and rocq/Limits.v.

func compatible(u, c cue.Value) bool {
	return u.Unify(c).Validate() == nil
}

func subsumed(u, c cue.Value) bool {
	return c.Subsume(u, cue.Raw()) == nil
}

// Mirrors Limits.v L2: compatibility_breaks_meet_law & subsumption_rejects_unobserved.
func TestRocqCompatibilityBreaksMeetLaw(t *testing.T) {
	ctx := cuecontext.New()
	unobserved := ctx.CompileString(`{x: _}`)
	c1 := ctx.CompileString(`{x: 1}`)
	c2 := ctx.CompileString(`{x: 2}`)

	if !compatible(unobserved, c1) {
		t.Fatalf("expected partial observation to be compatible with c1")
	}
	if !compatible(unobserved, c2) {
		t.Fatalf("expected partial observation to be compatible with c2")
	}
	if compatible(unobserved, c1.Unify(c2)) {
		t.Fatalf("expected partial observation to fail joint meet c1 & c2")
	}

	// Under subsumption (TripleAdjonction.v), both individual checks reject the partial observation.
	if subsumed(unobserved, c1) || subsumed(unobserved, c2) {
		t.Fatalf("expected subsumption to reject unobserved field for both c1 and c2")
	}
}

// Mirrors Limits.v L3: compatible_iff_subsumed, compatible_meet_concrete,
// and compatible_unify_concrete (including permutation invariance).
func TestRocqCompatibleIffSubsumedWhenConcrete(t *testing.T) {
	ctx := cuecontext.New()

	observations := []string{
		`{x: 1, y: "a", ok: true}`,
		`{x: 5, y: "b", ok: false}`,
		`{x: 20, y: "c", ok: true}`,
	}
	constraints := []string{
		`{x: int & >=1}`,
		`{x: int & <=10}`,
		`{y: "a" | "b"}`,
		`{ok: true}`,
		`{x: 1}`,
	}

	var obsVals []cue.Value
	for _, s := range observations {
		v := ctx.CompileString(s)
		if err := v.Validate(cue.Concrete(true)); err != nil {
			t.Fatalf("observation %s is not concrete: %v", s, err)
		}
		obsVals = append(obsVals, v)
	}

	var cVals []cue.Value
	for _, s := range constraints {
		cVals = append(cVals, ctx.CompileString(s))
	}

	for i, u := range obsVals {
		// compatible_iff_subsumed
		for j, c := range cVals {
			gotCompat := compatible(u, c)
			gotSub := subsumed(u, c)
			if gotCompat != gotSub {
				t.Errorf("obs[%d] vs c[%d]: compatible=%v, subsumed=%v (must agree on concrete obs)", i, j, gotCompat, gotSub)
			}
		}

		// compatible_meet_concrete
		for j, c1 := range cVals {
			for k, c2 := range cVals {
				joint := compatible(u, c1.Unify(c2))
				sep := compatible(u, c1) && compatible(u, c2)
				if joint != sep {
					t.Errorf("obs[%d] vs c[%d]&c[%d]: joint=%v, sep=%v", i, j, k, joint, sep)
				}
			}
		}

		// compatible_unify_concrete + unify_perm (forward vs reverse order)
		fwd := ctx.CompileString(`_`)
		rev := ctx.CompileString(`_`)
		allSep := true
		for j := range cVals {
			fwd = fwd.Unify(cVals[j])
			rev = rev.Unify(cVals[len(cVals)-1-j])
			allSep = allSep && compatible(u, cVals[j])
		}
		if compatible(u, fwd) != allSep || compatible(u, rev) != allSep {
			t.Errorf("obs[%d]: unify permutation mismatch (fwd=%v, rev=%v, allSep=%v)",
				i, compatible(u, fwd), compatible(u, rev), allSep)
		}
	}
}

// Mirrors TripleAdjonction.v Section 4: preorder + meet semilattice laws via classifySubsumption.
func TestRocqSubsumptionPreorderAndMeetLaws(t *testing.T) {
	ctx := cuecontext.New()
	exprs := []string{
		`_`,
		`int`,
		`int & >=0`,
		`int & >=0 & <=10`,
		`5`,
		`"a" | "b"`,
		`"a"`,
		`{a: int, b?: string}`,
		`{a: int & >0, b: string}`,
	}

	vals := make([]cue.Value, len(exprs))
	for i, e := range exprs {
		vals[i] = ctx.CompileString(e)
	}

	for i, a := range vals {
		// Reflexivity: cle_refl
		if v := classifySubsumption(a, a); v != VerdictEqual {
			t.Errorf("reflexivity failed for %s: got %s", exprs[i], v)
		}
		// Idempotence: meet_idem
		if v := classifySubsumption(a, a.Unify(a)); v != VerdictEqual {
			t.Errorf("idempotence failed for %s: got %s", exprs[i], v)
		}

		for j, b := range vals {
			// Polarity: stricter <-> looser
			vAB := classifySubsumption(a, b)
			vBA := classifySubsumption(b, a)
			if vAB == VerdictStricter && vBA != VerdictLooser {
				t.Errorf("polarity failed for (%s, %s): %s vs %s", exprs[i], exprs[j], vAB, vBA)
			}
			if vAB == VerdictEqual && vBA != VerdictEqual {
				t.Errorf("symmetry of equal failed for (%s, %s): %s vs %s", exprs[i], exprs[j], vAB, vBA)
			}

			// Commutativity: meet_comm (skip bottom, where CUE returns an error value)
			ab := a.Unify(b)
			ba := b.Unify(a)
			if ab.Validate() == nil && ba.Validate() == nil {
				if v := classifySubsumption(ab, ba); v != VerdictEqual {
					t.Errorf("commutativity failed for (%s, %s): got %s", exprs[i], exprs[j], v)
				}
				// Monotonicity / meet_lb1: adding a constraint never loosens the envelope
				vTight := classifySubsumption(a, ab)
				if vTight.IsUnsafe() {
					t.Errorf("adding constraint %s to %s produced unsafe verdict %s", exprs[j], exprs[i], vTight)
				}
			}

			// Transitivity: cle_trans
			for k, c := range vals {
				if subsumed(a, b) && subsumed(b, c) && !subsumed(a, c) {
					t.Errorf("transitivity failed for %s <= %s <= %s", exprs[i], exprs[j], exprs[k])
				}
			}
		}
	}
}

// Mirrors TripleAdjonction.v Section 3: minimal_models_distinct & no_initial_model.
func TestRocqDisjunctionNoLeastModel(t *testing.T) {
	ctx := cuecontext.New()
	disj := ctx.CompileString(`"a" | "b"`)
	ma := ctx.CompileString(`"a"`)
	mb := ctx.CompileString(`"b"`)

	if v := classifySubsumption(disj, ma); v != VerdictStricter {
		t.Fatalf("expected Ma to be stricter than disjunction, got %s", v)
	}
	if v := classifySubsumption(disj, mb); v != VerdictStricter {
		t.Fatalf("expected Mb to be stricter than disjunction, got %s", v)
	}
	if v := classifySubsumption(ma, mb); v != VerdictIncomparable {
		t.Fatalf("expected minimal models Ma and Mb to be incomparable, got %s", v)
	}
	if ma.Unify(mb).Validate() == nil {
		t.Fatalf("expected Ma & Mb to conflict (bottom)")
	}
}

// Mirrors docs/formal-limits.md Limit 5: closed structs (`close(...)`).
// Under `cue.Raw()` (used by classifySubsumption, without `cue.Schema()`):
//   - `close({a: int})` is strictly tighter than `{a: int}` (VerdictStricter),
//     and removing `close(...)` is caught as VerdictLooser.
//   - Compatibility (`Unify().Validate()`) and `cue.Final()` enforce closedness
//     against open data literals (`{a: 1}` vs `{a: 1, b: 2}`).
//   - Under `cue.Raw()`, an open literal `{a: 1}` is NOT subsumed by `close({a: int})`
//     because CUE treats unclosed struct literals as open (use `cue.Final()` for data).
func TestRocqLimit5ClosedStructs(t *testing.T) {
	ctx := cuecontext.New()
	openStruct := ctx.CompileString(`{a: int}`)
	closedStruct := ctx.CompileString(`close({a: int})`)
	extraObs := ctx.CompileString(`{a: 1, b: 2}`)
	exactObs := ctx.CompileString(`{a: 1}`)

	// Compatibility (`cue vet`) enforces closedness.
	if !compatible(extraObs, openStruct) {
		t.Errorf("expected {a: 1, b: 2} to be compatible with open {a: int}")
	}
	if compatible(extraObs, closedStruct) {
		t.Errorf("expected {a: 1, b: 2} to conflict with close({a: int})")
	}
	if !compatible(exactObs, closedStruct) {
		t.Errorf("expected {a: 1} to be compatible with close({a: int})")
	}

	// `cue.Final()` subsumption enforces closedness on concrete observations.
	if closedStruct.Subsume(extraObs, cue.Final()) == nil {
		t.Errorf("expected close({a: int}).Subsume({a: 1, b: 2}, Final) to fail")
	}
	if closedStruct.Subsume(exactObs, cue.Final()) != nil {
		t.Errorf("expected close({a: int}).Subsume({a: 1}, Final) to succeed")
	}

	// Under `cue.Raw()` (classifySubsumption), adding/removing `close(...)` is tracked.
	if v := classifySubsumption(openStruct, closedStruct); v != VerdictStricter {
		t.Errorf("expected classifySubsumption({a: int}, close({a: int})) = stricter, got %s", v)
	}
	if v := classifySubsumption(closedStruct, openStruct); v != VerdictLooser {
		t.Errorf("expected classifySubsumption(close({a: int}), {a: int}) = looser, got %s", v)
	}
	// Open literal `{a: 1}` is not subsumed by `close({a: int})` under `cue.Raw()`.
	if subsumed(exactObs, closedStruct) {
		t.Errorf("expected close({a: int}).Subsume({a: 1}, Raw) to fail on open struct literal")
	}
}

// Mirrors docs/formal-limits.md Limit 5: defaults (`*`) diverge from a plain
// semilattice in two ways:
//   - `(*1 | int) & 2` overrides the default to `2` (no conflict), and
//     `(*1 | int) & (*2 | int)` drops conflicting defaults back to `int`.
//   - Under `cue.Raw()+cue.Schema()`, `int == (*1 | int)` and `int == (*2 | int)`
//     yet `(*1 | int)` and `(*2 | int)` are VerdictIncomparable (non-transitive).
func TestRocqLimit5Defaults(t *testing.T) {
	ctx := cuecontext.New()
	plain := ctx.CompileString(`int`)
	d1 := ctx.CompileString(`*1 | int`)
	d2 := ctx.CompileString(`*2 | int`)
	lit2 := ctx.CompileString(`2`)

	// Default value of d1 is 1, yet unifying with 2 succeeds (non-monotonic wrt default projection).
	def, hasDef := d1.Default()
	if !hasDef {
		t.Fatalf("expected *1 | int to have a default")
	}
	if n, err := def.Int64(); err != nil || n != 1 {
		t.Fatalf("expected default of *1 | int to be 1, got %v (err=%v)", n, err)
	}
	overridden := d1.Unify(lit2)
	if err := overridden.Validate(cue.Concrete(true)); err != nil {
		t.Fatalf("expected (*1 | int) & 2 to succeed, got %v", err)
	}
	if n, err := overridden.Int64(); err != nil || n != 2 {
		t.Fatalf("expected (*1 | int) & 2 = 2, got %v (err=%v)", n, err)
	}

	// Conflicting defaults on the same base type cancel rather than producing bottom.
	merged := d1.Unify(d2)
	if err := merged.Validate(); err != nil {
		t.Fatalf("expected (*1 | int) & (*2 | int) not to conflict, got %v", err)
	}
	if err := merged.Validate(cue.Concrete(true)); err == nil {
		t.Errorf("expected (*1 | int) & (*2 | int) to lose its concrete default")
	}
	if v := classifySubsumption(plain, merged); v != VerdictEqual {
		t.Errorf("expected (*1 | int) & (*2 | int) to equal int under subsumption, got %s", v)
	}

	// Document non-transitivity of Raw+Schema subsumption on defaults:
	// int == (*1 | int) and int == (*2 | int), yet (*1 | int) and (*2 | int) are incomparable.
	if v := classifySubsumption(plain, d1); v != VerdictEqual {
		t.Errorf("expected classifySubsumption(int, *1 | int) = equal, got %s", v)
	}
	if v := classifySubsumption(plain, d2); v != VerdictEqual {
		t.Errorf("expected classifySubsumption(int, *2 | int) = equal, got %s", v)
	}
	if v := classifySubsumption(d1, d2); v != VerdictIncomparable {
		t.Errorf("expected classifySubsumption(*1 | int, *2 | int) = incomparable, got %s", v)
	}
}

// Mirrors docs/formal-limits.md Limit 5: comprehensions.
// Static comprehensions evaluate to ordinary structs and satisfy subsumption;
// open comprehensions over unconstrained maps demonstrate subsumption
// incompleteness: `compatible(goodObs, schema)` is true while `schema.Subsume(goodObs)`
// returns an error.
func TestRocqLimit5Comprehensions(t *testing.T) {
	ctx := cuecontext.New()

	staticComp := ctx.CompileString(`{for k, v in {a: 1, b: 2} { (k): v }}`)
	literal := ctx.CompileString(`{a: 1, b: 2}`)
	if v := classifySubsumption(staticComp, literal); v != VerdictEqual {
		t.Errorf("expected static comprehension to equal literal struct, got %s", v)
	}

	schema := ctx.CompileString(`{
		in: [string]: int
		out: {for k, v in in { (k): v + 1 }}
	}`)
	goodObs := ctx.CompileString(`{in: {a: 1}, out: {a: 2}}`)
	badObs := ctx.CompileString(`{in: {a: 1}, out: {a: 99}}`)

	if !compatible(goodObs, schema) {
		t.Errorf("expected valid comprehension instance to be compatible with schema")
	}
	if compatible(badObs, schema) {
		t.Errorf("expected inconsistent comprehension instance to conflict with schema")
	}
	// Document subsumption incompleteness (Limit 5): even on a concrete valid
	// observation, `schema.Subsume(goodObs)` fails on an open comprehension.
	if subsumed(goodObs, schema) {
		t.Errorf("expected open comprehension subsumption to be incomplete (if CUE now decides this, update Limit 5)")
	}
	if subsumed(badObs, schema) {
		t.Errorf("expected inconsistent comprehension instance not to be subsumed by schema")
	}
}
