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
	return c.Subsume(u, cue.Raw(), cue.Schema()) == nil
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
