# Lean 4 model of the envelope

A self-contained **Lean 4** (`leanprover/lean4:v4.36.0`) formalization of the model in [Adjunctions](../docs/adjunctions.md) and [its limits](../docs/formal-limits.md), using only Lean 4 core (`Init`, zero external dependencies or Mathlib). It mirrors the Rocq formalization in [`rocq/`](../rocq/).

```text
lean/
  README.md                    this file
  lean-toolchain               pins leanprover/lean4:v4.36.0
  lakefile.toml                Lake library target (TripleAdjunction)
  TripleAdjunction.lean        root module
  TripleAdjunction/Core.lean   posetal adjunctions, Horn vs. disjunction, CUE lattice, co-generation soundness
  TripleAdjunction/Limits.lean formal limits L1, L2 (partial observation counterexample), and L3 (concrete atoms)
```

## Theorem index

### `TripleAdjunction/Core.lean`

| Section | Theorems | What it establishes |
| --- | --- | --- |
| 1. Posetal adjunctions | `right_adjoint_preserves_meets`, `left_adjoint_preserves_joins` | Right adjoints preserve meets (abstract form of `γ(c₁ & c₂) = γ(c₁) ∩ γ(c₂)`); left adjoints preserve joins |
| 1. Triple adjunction | `gamma_preserves_meets`, `F_preserves_joins`, `U_preserves_meets_and_joins` | Corollaries for `F ⊣ U ⊣ γ` |
| 2. Horn fragment | `leastModel_isModel`, `leastModel_isLeast`, `initial_model_unique` | Horn theories have a unique initial model, so `F` exists |
| 3. Disjunction | `Ma_minimal`, `Mb_minimal`, `minimal_models_distinct`, `no_initial_model` | Disjunction (`pa ∨ pb`, analogous to CUE `\|`) yields multiple minimal models and no initial model (`F` does not exist) |
| 4. CUE semilattice | `galois`, `gamma_meet`, `validate_correct`, `sample_sound` | Subsumption-based concretization composes under meet; rejection sampling around any arbitrary `llm` is sound |
| 4. Composition | `unify_perm`, `unify_app`, `unify_dup`, `gamma_unify`, `validate_unify`, `cogeneration_sound` | Team constraints compose without coordination (order- and duplication-independent) |

### `TripleAdjunction/Limits.lean`

| Limit | Theorems | What it establishes |
| --- | --- | --- |
| L1 | `identity_triple` | `TripleAdj` is inhabited on `PropPO`, so section 1 is non-vacuous, though disconnected from section 4's CUE model |
| L2 | `compatibility_breaks_meet_law`, `subsumption_rejects_unobserved`, `unobserved_not_concrete` | `cue vet` checks compatibility (`U(s) & c ≠ ⊥`), not subsumption (`U(s) & c = U(s)`); on a partial observation (`U(s) = _`), `γ(c₁ & c₂) = γ(c₁) ∧ γ(c₂)` fails |
| L3 | `compatible_meet_split`, `compatible_iff_subsumed`, `compatible_meet_concrete` | When `U(s)` is concrete (an atom of the lattice on constrained paths), compatibility equals subsumption and the meet law is restored |

## Build and axiom audit

With Lean 4 (`elan` + `lake`) installed:

```sh
mise run check-lean    # from the repository root
# or, by hand:
cd lean && lake build
```

`lake build` prints the exact axiom footprint for the main theorems and fails in CI if `sorryAx` appears:

- `TripleAdjunction.no_initial_model`: no axioms
- `TripleAdjunction.gamma_preserves_meets`: no axioms
- `TripleAdjunction.compatible_meet_concrete`: no axioms
- `TripleAdjunction.cogeneration_sound`: standard Lean core only (`propext`, `Quot.sound`)
- `TripleAdjunction.compatibility_breaks_meet_law`: standard Lean core only (`propext`, `Classical.choice`, `Quot.sound`)

The lattice laws (`MeetSemilattice`, `BoundedMeetSemilattice`) are typeclass parameters, not global axioms.
