import TripleAdjunction.Core

/-!
# Limits of the Model in `TripleAdjunction/Core.lean`

Lean 4 counterpart of `rocq/Limits.v`:

- **L1**: `TripleAdj` is satisfiable (`identity_triple` on `PropPO`), so section 1
  is not vacuous, yet nothing in `TripleAdjunction/Core.lean` connects it to CUE.
- **L2**: `TripleAdjunction/Core.lean` accepts a system by *subsumption*
  (`U(s) & c = U(s)`), whereas `cue vet` checks *compatibility*
  (`U(s) & c ≠ ⊥`). Under compatibility, `γ(c₁ & c₂) = γ(c₁) ∧ γ(c₂)` is
  false for partial observations (`compatibility_breaks_meet_law`).
- **L3**: When the observation is *concrete* (an atom of the lattice on the
  constrained paths), compatibility and subsumption coincide
  (`compatible_iff_subsumed`, `compatible_meet_concrete`).
-/

namespace TripleAdjunction

/-! ## L1. `TripleAdj` is satisfiable (identity on `Prop`) -/

def PropPO : PO where
  carrier := Prop
  leq := fun a b => a → b
  leq_refl := fun _ x => x
  leq_trans := fun f g x => g (f x)

/-- Non-vacuity witness for section 1 (still disconnected from section 4). -/
def identity_triple : TripleAdj PropPO PropPO where
  F := id
  U := id
  gamma := id
  adj_FU := fun _ _ => Iff.rfl
  adj_Ug := fun _ _ => Iff.rfl

/-! ## L3. General theorem: compatibility with concrete observations -/

/-- Meet semilattice extended with bottom (`_|_`, a CUE conflict). -/
class BoundedMeetSemilattice (Cstr : Type u) extends MeetSemilattice Cstr where
  bot : Cstr
  meet_bot : ∀ x, meet bot x = bot

export BoundedMeetSemilattice (bot meet_bot)

section Compatibility
variable {Cstr : Type u} [BoundedMeetSemilattice Cstr] {Sys : Type v} (U_obs : Sys → Cstr)

/-- What `cue vet` checks: unification does not conflict. -/
def compatible (c : Cstr) (s : Sys) : Prop :=
  meet (U_obs s) c ≠ bot

/-- One direction always holds: if the joint check passes, each separate check passes. -/
theorem compatible_meet_split (c₁ c₂ : Cstr) (s : Sys)
    (h : compatible U_obs (meet c₁ c₂) s) :
    compatible U_obs c₁ s ∧ compatible U_obs c₂ s := by
  unfold compatible at *
  constructor
  · intro e
    apply h
    rw [meet_assoc, e, meet_bot]
  · intro e
    apply h
    rw [meet_comm c₁ c₂, meet_assoc, e, meet_bot]

/-- A concrete observation is an atom: not bottom, and every constraint either
    accepts it unchanged or conflicts with it. -/
def concrete (o : Cstr) : Prop :=
  o ≠ bot ∧ ∀ c, meet o c = o ∨ meet o c = bot

/-- For a concrete observation, compatibility is subsumption. -/
theorem compatible_iff_subsumed (s : Sys) (c : Cstr) (hc : concrete (U_obs s)) :
    compatible U_obs c s ↔ cle (U_obs s) c := by
  rcases hc with ⟨hnb, hat⟩
  unfold compatible cle
  constructor
  · intro h
    rcases hat c with e | e
    · exact e
    · exact absurd e h
  · intro e
    rw [e]
    exact hnb

/-- The validation law holds under compatibility, provided the observation is concrete. -/
theorem compatible_meet_concrete (c₁ c₂ : Cstr) (s : Sys) (hc : concrete (U_obs s)) :
    compatible U_obs (meet c₁ c₂) s ↔ compatible U_obs c₁ s ∧ compatible U_obs c₂ s := by
  constructor
  · exact compatible_meet_split U_obs c₁ c₂ s
  · rintro ⟨h₁, h₂⟩
    have s₁ := (compatible_iff_subsumed U_obs s c₁ hc).1 h₁
    have s₂ := (compatible_iff_subsumed U_obs s c₂ hc).1 h₂
    unfold compatible cle at *
    rw [meet_assoc, s₁, s₂]
    exact hc.1

end Compatibility

/-! ## L2. Counterexample: a partial observation -/

/-- One CUE field: `_` (top), a literal, or `_|_` (bottom). -/
inductive Field where
  | top
  | lit (n : Nat)
  | bot
  deriving DecidableEq

def fmeet : Field → Field → Field
  | .top, z => z
  | z, .top => z
  | .bot, _ => .bot
  | _, .bot => .bot
  | .lit a, .lit b => if a == b then .lit a else .bot

theorem fmeet_comm (x y : Field) : fmeet x y = fmeet y x := by
  cases x <;> cases y <;> simp [fmeet]
  rename_i a b
  split <;> split <;> simp_all

theorem fmeet_idem (x : Field) : fmeet x x = x := by
  cases x <;> simp [fmeet]

theorem fmeet_top (x : Field) : fmeet .top x = x := by
  cases x <;> rfl

theorem fmeet_bot (x : Field) : fmeet .bot x = .bot := by
  cases x <;> rfl

theorem fmeet_assoc (x y z : Field) : fmeet x (fmeet y z) = fmeet (fmeet x y) z := by
  cases x with
  | top => rfl
  | bot => simp [fmeet_bot]
  | lit a =>
    cases y with
    | top => simp [fmeet]
    | bot => cases z <;> rfl
    | lit b =>
      cases z with
      | top =>
        simp only [fmeet]
        cases Nat.decEq a b with
        | isTrue h => subst h; simp
        | isFalse h => simp [h]
      | bot =>
        simp only [fmeet]
        cases Nat.decEq a b with
        | isTrue h => subst h; simp
        | isFalse h => simp [h]
      | lit c =>
        simp only [fmeet]
        cases Nat.decEq a b with
        | isTrue hab =>
          subst hab
          cases Nat.decEq a c with
          | isTrue hac => subst hac; simp
          | isFalse hac => simp [hac]
        | isFalse hab =>
          cases Nat.decEq b c with
          | isTrue hbc => subst hbc; simp [hab]
          | isFalse hbc => simp [hab, hbc]

instance : BoundedMeetSemilattice Field where
  meet := fmeet
  top := .top
  bot := .bot
  meet_assoc := fmeet_assoc
  meet_comm := fmeet_comm
  meet_idem := fmeet_idem
  meet_top := fmeet_top
  meet_bot := fmeet_bot

/-- The system's field was not observed (translucency): `U(s) = _`.
    Team 1 requires `x: 1`, team 2 requires `x: 2`. -/
def unobserved (_ : Unit) : Field := .top

/-- Each separate `cue vet` passes, the joint one fails: the law
    `γ(c₁ & c₂) = γ(c₁) ∧ γ(c₂)` is false under compatibility. -/
theorem compatibility_breaks_meet_law :
    compatible unobserved (.lit 1) () ∧
    compatible unobserved (.lit 2) () ∧
    ¬ compatible unobserved (meet (.lit 1) (.lit 2)) () :=
  ⟨(fun h => nomatch h), (fun h => nomatch h), (fun h => h rfl)⟩

/-- Under subsumption (`TripleAdjunction.lean`), the unobserved value is rejected
    by both teams: that model is sound, but it is not the check `cue vet` runs. -/
theorem subsumption_rejects_unobserved :
    ¬ cle (unobserved ()) (.lit 1) ∧ ¬ cle (unobserved ()) (.lit 2) := by
  constructor <;> simp [cle, unobserved, meet, fmeet]

/-- And the observation is not concrete, as L3 requires. -/
theorem unobserved_not_concrete : ¬ concrete (unobserved ()) := by
  rintro ⟨_, h⟩
  rcases h (.lit 1) with e | e <;> simp [unobserved, meet, bot, fmeet] at e

end TripleAdjunction

#print axioms TripleAdjunction.compatible_meet_concrete
#print axioms TripleAdjunction.compatibility_breaks_meet_law
