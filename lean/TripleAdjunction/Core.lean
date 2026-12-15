/-!
# Co-generation: Triple Adjunction `F ⊣ U ⊣ γ`

Lean 4 counterpart of `rocq/TripleAdjonction.v` (zero external dependencies;
checked with Lean 4 core `Init` only).

Plan:
1. Posetal adjunctions (Galois connections) and `TripleAdj`: right adjoints
   preserve meets (limits), left adjoints preserve joins (colimits).
2. Liberal fragment (Horn clauses): the least (initial) model exists and is
   unique, so `F` is well-defined.
3. Disjunction (analogous to CUE `|`): two distinct minimal models and no
   initial model, so deterministic `F` does not exist.
4. CUE-like constraint semilattice (associative, commutative, idempotent meet
   `&` with top `_`), extraction `U`, concretization `γ`, decidable `validate`,
   arbitrary stochastic `llm` rejection sampling (`sample_sound`), order- and
   duplication-independent composition (`unify_perm`, `unify_dup`,
   `cogeneration_sound`).
-/

namespace TripleAdjunction

/-! ## 1. Posetal adjunctions and triple adjunction -/

/-- A preorder `(carrier, ≤)`. -/
structure PO where
  carrier : Type u
  leq : carrier → carrier → Prop
  leq_refl : ∀ x, leq x x
  leq_trans : ∀ {x y z}, leq x y → leq y z → leq x z

instance : CoeSort PO (Type u) := ⟨PO.carrier⟩

scoped infix:50 " ⊑ " => PO.leq _

/-- Posetal adjunction (Galois connection) `f ⊣ g`: `f a ⊑ b ↔ a ⊑ g b`. -/
def Adjoint {A B : PO} (f : A → B) (g : B → A) : Prop :=
  ∀ a b, B.leq (f a) b ↔ A.leq a (g b)

/-- Binary meet (greatest lower bound) in a preorder. -/
def IsMeet {A : PO} (x y m : A) : Prop :=
  A.leq m x ∧ A.leq m y ∧ ∀ z, A.leq z x → A.leq z y → A.leq z m

/-- Binary join (least upper bound) in a preorder. -/
def IsJoin {A : PO} (x y j : A) : Prop :=
  A.leq x j ∧ A.leq y j ∧ ∀ z, A.leq x z → A.leq y z → A.leq j z

section Adjunctions
variable {A B : PO} {f : A → B} {g : B → A}

theorem counit (h : Adjoint f g) (b : B) : B.leq (f (g b)) b :=
  (h (g b) b).2 (A.leq_refl (g b))

theorem unit (h : Adjoint f g) (a : A) : A.leq a (g (f a)) :=
  (h a (f a)).1 (B.leq_refl (f a))

theorem right_adjoint_monotone (h : Adjoint f g) {b₁ b₂ : B} (hb : B.leq b₁ b₂) :
    A.leq (g b₁) (g b₂) :=
  (h (g b₁) b₂).1 (B.leq_trans (counit h b₁) hb)

theorem left_adjoint_monotone (h : Adjoint f g) {a₁ a₂ : A} (ha : A.leq a₁ a₂) :
    B.leq (f a₁) (f a₂) :=
  (h a₁ (f a₂)).2 (A.leq_trans ha (unit h a₂))

/-- Right adjoints preserve meets (limits).
    Abstract theorem behind `γ(c₁ & c₂) = γ(c₁) ∩ γ(c₂)`. -/
theorem right_adjoint_preserves_meets (h : Adjoint f g) {b₁ b₂ m : B}
    (hm : IsMeet b₁ b₂ m) : IsMeet (g b₁) (g b₂) (g m) := by
  rcases hm with ⟨h₁, h₂, hglb⟩
  refine ⟨right_adjoint_monotone h h₁, right_adjoint_monotone h h₂, ?_⟩
  intro z hz₁ hz₂
  exact (h z m).1 (hglb (f z) ((h z b₁).2 hz₁) ((h z b₂).2 hz₂))

/-- Dually, left adjoints preserve joins (colimits). -/
theorem left_adjoint_preserves_joins (h : Adjoint f g) {a₁ a₂ j : A}
    (hj : IsJoin a₁ a₂ j) : IsJoin (f a₁) (f a₂) (f j) := by
  rcases hj with ⟨h₁, h₂, hlub⟩
  refine ⟨left_adjoint_monotone h h₁, left_adjoint_monotone h h₂, ?_⟩
  intro z hz₁ hz₂
  exact (h j z).2 (hlub (g z) ((h a₁ z).1 hz₁) ((h a₂ z).1 hz₂))

end Adjunctions

/-- Triple adjunction `F ⊣ U ⊣ γ` with extraction `U` in the middle.
    `C` = specifications / constraints, `S` = systems. -/
structure TripleAdj (C S : PO) where
  F : C → S
  U : S → C
  gamma : C → S
  adj_FU : Adjoint F U
  adj_Ug : Adjoint U gamma

section Triple
variable {C S : PO} (T : TripleAdj C S)

/-- Validation (`γ`) always composes: it preserves meets. -/
theorem gamma_preserves_meets {c₁ c₂ m : C} (hm : IsMeet c₁ c₂ m) :
    IsMeet (T.gamma c₁) (T.gamma c₂) (T.gamma m) :=
  right_adjoint_preserves_meets T.adj_Ug hm

/-- Free generation (`F`), when it exists, preserves joins. -/
theorem F_preserves_joins {c₁ c₂ j : C} (hj : IsJoin c₁ c₂ j) :
    IsJoin (T.F c₁) (T.F c₂) (T.F j) :=
  left_adjoint_preserves_joins T.adj_FU hj

/-- `U`, being both a left and right adjoint, preserves both meets and joins. -/
theorem U_preserves_meets_and_joins :
    (∀ {s₁ s₂ m : S}, IsMeet s₁ s₂ m → IsMeet (T.U s₁) (T.U s₂) (T.U m)) ∧
    (∀ {s₁ s₂ j : S}, IsJoin s₁ s₂ j → IsJoin (T.U s₁) (T.U s₂) (T.U j)) :=
  ⟨fun hm => right_adjoint_preserves_meets T.adj_FU hm,
   fun hj => left_adjoint_preserves_joins T.adj_Ug hj⟩

end Triple

/-! ## 2. Liberal fragment: Horn clauses have a unique initial model -/

section Horn
variable {Atom : Type u}

/-- Interpretation = set of true atoms. -/
abbrev Interp (Atom : Type u) := Atom → Prop

structure Clause (Atom : Type u) where
  body : List Atom
  head : Atom

abbrev Theory (Atom : Type u) := List (Clause Atom)

def sat (M : Interp Atom) (cl : Clause Atom) : Prop :=
  (∀ x ∈ cl.body, M x) → M cl.head

def IsModel (P : Theory Atom) (M : Interp Atom) : Prop :=
  ∀ cl ∈ P, sat M cl

def inclI (M N : Interp Atom) : Prop :=
  ∀ x, M x → N x

/-- `F(P)`: intersection of all models of `P`. -/
def leastModel (P : Theory Atom) : Interp Atom :=
  fun x => ∀ M, IsModel P M → M x

theorem leastModel_isModel (P : Theory Atom) : IsModel P (leastModel P) := by
  intro cl hcl hbody M hM
  exact hM cl hcl (fun x hx => hbody x hx M hM)

theorem leastModel_isLeast (P : Theory Atom) {M : Interp Atom} (hM : IsModel P M) :
    inclI (leastModel P) M :=
  fun _ hx => hx M hM

/-- Uniqueness: any two initial models coincide extensionally. -/
theorem initial_model_unique (P : Theory Atom) {M₁ M₂ : Interp Atom}
    (hM₁ : IsModel P M₁) (hL₁ : ∀ N, IsModel P N → inclI M₁ N)
    (hM₂ : IsModel P M₂) (hL₂ : ∀ N, IsModel P N → inclI M₂ N) :
    ∀ x, M₁ x ↔ M₂ x :=
  fun x => ⟨hL₁ M₂ hM₂ x, hL₂ M₁ hM₁ x⟩

end Horn

/-! ## 3. Disjunction: no initial model, multiple minimal models -/

section Disjunction

/-- Two-atom theory with a single disjunctive constraint `pa ∨ pb`
    (CUE analogue: `x: "a" | "b"`). -/
inductive Atom2 where
  | pa
  | pb
  deriving DecidableEq

def dmodel (M : Atom2 → Prop) : Prop := M .pa ∨ M .pb

def minimal (M : Atom2 → Prop) : Prop :=
  dmodel M ∧ ∀ N, dmodel N → (∀ x, N x → M x) → (∀ x, M x → N x)

def Ma : Atom2 → Prop := fun x => x = .pa
def Mb : Atom2 → Prop := fun x => x = .pb

theorem Ma_minimal : minimal Ma := by
  refine ⟨Or.inl rfl, ?_⟩
  intro N hN hsub x hx
  cases hx
  rcases hN with ha | hb
  · exact ha
  · cases hsub .pb hb

theorem Mb_minimal : minimal Mb := by
  refine ⟨Or.inr rfl, ?_⟩
  intro N hN hsub x hx
  cases hx
  rcases hN with ha | hb
  · cases hsub .pa ha
  · exact hb

theorem minimal_models_distinct : ¬ (∀ x, Ma x ↔ Mb x) := by
  intro h
  have hmb : Mb .pa := (h .pa).1 rfl
  cases hmb

/-- No initial model exists: deterministic generation `F` does not exist
    outside the liberal fragment. -/
theorem no_initial_model :
    ¬ ∃ M, dmodel M ∧ ∀ N, dmodel N → ∀ x, M x → N x := by
  rintro ⟨M, hM, hleast⟩
  rcases hM with ha | hb
  · have hc : Mb .pa := hleast Mb (Or.inr rfl) .pa ha
    cases hc
  · have hc : Ma .pb := hleast Ma (Or.inl rfl) .pb hb
    cases hc

end Disjunction

/-! ## 4. CUE constraints, extraction, concretization, validation -/

section CUE

/-- Meet semilattice with top (`&` and `_` in CUE). -/
class MeetSemilattice (Cstr : Type u) where
  meet : Cstr → Cstr → Cstr
  top : Cstr
  meet_assoc : ∀ x y z, meet x (meet y z) = meet (meet x y) z
  meet_comm : ∀ x y, meet x y = meet y x
  meet_idem : ∀ x, meet x x = x
  meet_top : ∀ x, meet top x = x

export MeetSemilattice (meet top meet_assoc meet_comm meet_idem meet_top)

/-- Induced subsumption order: `x ⊑ y` iff `x & y = x`. -/
def cle {Cstr : Type u} [MeetSemilattice Cstr] (x y : Cstr) : Prop :=
  meet x y = x

section LatticeOrder
variable {Cstr : Type u} [MeetSemilattice Cstr]

theorem cle_refl (x : Cstr) : cle x x :=
  meet_idem x

theorem cle_trans {x y z : Cstr} (hxy : cle x y) (hyz : cle y z) : cle x z := by
  unfold cle at *
  rw [← hxy, ← meet_assoc, hyz]

theorem meet_lb1 (x y : Cstr) : cle (meet x y) x := by
  unfold cle
  rw [meet_comm (meet x y) x, meet_assoc, meet_idem]

theorem meet_lb2 (x y : Cstr) : cle (meet x y) y := by
  unfold cle
  rw [← meet_assoc, meet_idem]

theorem meet_glb {x y z : Cstr} (hx : cle z x) (hy : cle z y) : cle z (meet x y) := by
  unfold cle at *
  rw [meet_assoc, hx, hy]

def cpo (Cstr : Type u) [MeetSemilattice Cstr] : PO where
  carrier := Cstr
  leq := cle
  leq_refl := cle_refl
  leq_trans := cle_trans

theorem meet_is_meet (x y : Cstr) : @IsMeet (cpo Cstr) x y (meet (Cstr := Cstr) x y) :=
  ⟨meet_lb1 x y, meet_lb2 x y, fun _ hx hy => meet_glb hx hy⟩

end LatticeOrder

section Concretization
variable {Cstr : Type u} [MeetSemilattice Cstr] {Sys : Type v} (U_obs : Sys → Cstr)

/-- Concretization: `γ(c)` = systems whose observation is subsumed by `c`. -/
def gammaC (c : Cstr) (s : Sys) : Prop :=
  cle (U_obs s) c

/-- Elementary Galois connection: `α(X) ⊑ c ↔ X ⊆ γ(c)`. -/
theorem galois (X : Sys → Prop) (c : Cstr) :
    (∀ s, X s → cle (U_obs s) c) ↔ (∀ s, X s → gammaC U_obs c s) :=
  Iff.rfl

theorem gamma_monotone {c₁ c₂ : Cstr} {s : Sys} (h : cle c₁ c₂)
    (hs : gammaC U_obs c₁ s) : gammaC U_obs c₂ s :=
  cle_trans hs h

theorem gamma_top (s : Sys) : gammaC U_obs top s := by
  unfold gammaC cle
  rw [meet_comm]
  exact meet_top (U_obs s)

/-- Central theorem: `γ(c₁ & c₂) = γ(c₁) ∩ γ(c₂)`. -/
theorem gamma_meet (c₁ c₂ : Cstr) (s : Sys) :
    gammaC U_obs (meet c₁ c₂) s ↔ gammaC U_obs c₁ s ∧ gammaC U_obs c₂ s := by
  unfold gammaC
  constructor
  · intro h
    exact ⟨cle_trans h (meet_lb1 c₁ c₂), cle_trans h (meet_lb2 c₁ c₂)⟩
  · rintro ⟨h₁, h₂⟩
    exact meet_glb h₁ h₂

/-! ### Decidable validation (CUE unification) -/

def validate [DecidableRel (cle (Cstr := Cstr))] (c : Cstr) (s : Sys) : Bool :=
  decide (cle (U_obs s) c)

theorem validate_correct [DecidableRel (cle (Cstr := Cstr))] (c : Cstr) (s : Sys) :
    validate U_obs c s = true ↔ gammaC U_obs c s := by
  unfold validate gammaC
  exact decide_eq_true_iff

/-! ### Arbitrary stochastic LLM + rejection sampling -/

/-- Rejection sampling: try seeds until `validate` accepts.
    No assumption is made on `llm`. -/
def sample [DecidableRel (cle (Cstr := Cstr))] {Seed : Type w}
    (llm : Seed → Cstr → Sys) : List Seed → Cstr → Option Sys
  | [], _ => none
  | sd :: rest, c =>
      let s := llm sd c
      if validate U_obs c s then some s else sample llm rest c

/-- Soundness: whatever `llm` proposes, any returned system satisfies `c`. -/
theorem sample_sound [DecidableRel (cle (Cstr := Cstr))] {Seed : Type w}
    (llm : Seed → Cstr → Sys) :
    ∀ (seeds : List Seed) (c : Cstr) (s : Sys),
      sample U_obs llm seeds c = some s → gammaC U_obs c s
  | [], _, _, h => by cases h
  | sd :: rest, c, s, h => by
      simp only [sample] at h
      cases hv : validate U_obs c (llm sd c) with
      | true =>
          rw [hv] at h
          simp only [↓reduceIte, Option.some.injEq] at h
          subst h
          exact (validate_correct U_obs c (llm sd c)).1 hv
      | false =>
          rw [hv] at h
          simp only [Bool.false_eq_true, ↓reduceIte] at h
          exact sample_sound llm rest c s h

/-! ### Coordination-free composition -/

/-- Conjunction of a list of constraints from independent teams. -/
def unify (l : List Cstr) : Cstr :=
  l.foldr meet top

/-- Arrival order does not matter. -/
theorem unify_perm {l l' : List Cstr} (hp : List.Perm l l') :
    unify l = unify l' := by
  induction hp with
  | nil => rfl
  | cons x _ ih =>
      simp only [unify, List.foldr_cons] at ih ⊢
      rw [ih]
  | swap x y l =>
      simp only [unify, List.foldr_cons]
      rw [meet_assoc, meet_assoc, meet_comm y x]
  | trans _ _ ih₁ ih₂ =>
      exact ih₁.trans ih₂

theorem unify_app (l l' : List Cstr) :
    unify (l ++ l') = meet (unify l) (unify l') := by
  induction l with
  | nil =>
      simp only [List.nil_append, unify, List.foldr_nil]
      exact (meet_top (unify l')).symm
  | cons c l ih =>
      simp only [List.cons_append, unify, List.foldr_cons] at ih ⊢
      rw [ih, meet_assoc]

/-- Repeating constraints is idempotent. -/
theorem unify_dup (l : List Cstr) : unify (l ++ l) = unify l := by
  rw [unify_app, meet_idem]

/-- Validating against the conjunction equals validating against every constraint. -/
theorem gamma_unify (l : List Cstr) (s : Sys) :
    gammaC U_obs (unify l) s ↔ ∀ c ∈ l, gammaC U_obs c s := by
  induction l with
  | nil =>
      exact ⟨(fun _ _ h => nomatch h), (fun _ => gamma_top U_obs s)⟩
  | cons c l ih =>
      simp only [unify, List.foldr_cons, List.mem_cons] at ih ⊢
      rw [gamma_meet, ih]
      constructor
      · rintro ⟨hc, hl⟩ c' (rfl | hc')
        · exact hc
        · exact hl c' hc'
      · intro h
        exact ⟨h c (Or.inl rfl), fun c' hc' => h c' (Or.inr hc')⟩

theorem validate_unify [DecidableRel (cle (Cstr := Cstr))] (l : List Cstr) (s : Sys) :
    validate U_obs (unify l) s = l.all (fun c => validate U_obs c s) := by
  cases h : l.all (fun c => validate U_obs c s) with
  | true =>
      have hall : ∀ c ∈ l, validate U_obs c s = true := List.all_eq_true.mp h
      exact (validate_correct U_obs (unify l) s).2
        ((gamma_unify U_obs l s).2 fun c hc => (validate_correct U_obs c s).1 (hall c hc))
  | false =>
      cases hv : validate U_obs (unify l) s with
      | false => rfl
      | true =>
          have hall : ∀ c ∈ l, validate U_obs c s = true := fun c hc =>
            (validate_correct U_obs c s).2
              (((gamma_unify U_obs l s).1 ((validate_correct U_obs (unify l) s).1 hv)) c hc)
          have ht : l.all (fun c => validate U_obs c s) = true := List.all_eq_true.mpr hall
          rw [h] at ht
          cases ht

/-- Final synthesis: regardless of constraint order and LLM behavior,
    every accepted system satisfies every team's constraint. -/
theorem cogeneration_sound [DecidableRel (cle (Cstr := Cstr))] {Seed : Type w}
    (llm : Seed → Cstr → Sys) (seeds : List Seed) {l l' : List Cstr} {s : Sys}
    (hp : List.Perm l l') (hs : sample U_obs llm seeds (unify l) = some s) :
    gammaC U_obs (unify l') s ∧ ∀ c ∈ l', gammaC U_obs c s := by
  have h := sample_sound U_obs llm seeds (unify l) s hs
  rw [unify_perm hp] at h
  exact ⟨h, (gamma_unify U_obs l' s).1 h⟩

end Concretization
end CUE

end TripleAdjunction

#print axioms TripleAdjunction.cogeneration_sound
#print axioms TripleAdjunction.no_initial_model
#print axioms TripleAdjunction.gamma_preserves_meets
