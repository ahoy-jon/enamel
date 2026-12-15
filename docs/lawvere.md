# Lawvere, CUE, and the Triple Adjunction

This document examines how F. William Lawvere's categorical foundations (*Functorial Semantics of Algebraic Theories*, 1963; *Adjointness in Foundations*, 1969; *Equality in Hyperdoctrines*, 1970) relate to CUE's constraint lattice, Enamel's triple adjunction `F ⊣ U ⊣ γ` ([Adjunctions](adjunctions.md), [`rocq/`](../rocq/), [`lean/`](../lean/)), and effectful computation layers such as Kyo.

## 1. Thesis: What Is Structural vs. What Is Analogy

Three claims sit behind this exploration:

1. **Concepts emerge from relationships, not only from internal representations.** Lawvere replaces set-membership foundations with universal properties expressed through adjoint functors (`F ⊣ U`).
2. **Formalization is not cognition, and specification is not construction.** Discovering or understanding a system (Peter Naur's *Programming as Theory Building*) is distinct from writing down a formal envelope that constrains it.
3. **CUE's lattice already carries part of the categorical machinery, and leaves the rest explicit.** The gap between "a lattice of constraints" and "a full Lawvere hyperdoctrine or functorial semantics" is informative: it tells us what CUE decides deterministically and what must live outside CUE (adapters, stochastic generators, effect handlers).

Distinguishing three levels clarifies the division of labor:

| Level | Question | Role in Enamel |
| --- | --- | --- |
| Epistemology | What do we know? | Observations emitted by deterministic adapters (`U(s)`) |
| Ontology | What is the system? | Real implementation and runtime behavior (`s ∈ Sys`) |
| Formalization | What must hold? | Authored constraints and unified envelope (`E = O ⊓ I ⊓ P`) |

## 2. Lawvere's Core Mechanism: Adjunctions (`F ⊣ U`)

Given two categories `A` and `B` and two functors `F : A -> B` and `U : B -> A`, `F` is **left adjoint** to `U` (written `F ⊣ U`) when there is a natural bijection:

```text
Hom_B(F(A), B)  ≅  Hom_A(A, U(B))
```

Two ways of building a relationship are structurally equivalent:

- **Direction 1:** freely lift `A` into `B` via `F`, then map `F(A) -> B`.
- **Direction 2:** forget or extract structure from `B` into `A` via `U`, then map `A -> U(B)`.

The textbook example is `FreeGroup ⊣ Forget` between `Set` and `Grp` (or `FreeMonoid ⊣ Forget` with `X ↦ X*`). Choosing a homomorphism out of the free structure on generators `X` is uniquely determined by choosing images for the elements of `X` in the underlying set `U(G)`.

### The posetal specialization (thin categories)

When `A` and `B` are preorders (at most one morphism `x -> y`, written `x ⊑ y`), the natural bijection simplifies to a **Galois connection**:

```text
f(a) ⊑ b   ⟺   a ⊑ g(b)
```

Two theorems follow immediately (machine-checked in [`rocq/TripleAdjonction.v`](../rocq/TripleAdjonction.v) and [`lean/TripleAdjunction/Core.lean`](../lean/TripleAdjunction/Core.lean)):

1. **Right adjoints preserve meets (limits):** `g(b₁ ⊓ b₂) = g(b₁) ⊓ g(b₂)`.
2. **Left adjoints preserve joins (colimits):** `f(a₁ ⊔ a₂) = f(a₁) ⊔ f(a₂)`.

### Honest boundary: preorders vs. full categories

The mechanized formalizations in `rocq/` and `lean/` establish `F ⊣ U ⊣ γ` on **preorders**, not yet on non-thin categories with rich morphisms between systems. That is already enough to prove the central validation law (`γ(c₁ & c₂) = γ(c₁) ∩ γ(c₂)`) and coordination-free accretion. Lifting it to full Lawvere functorial semantics requires defining what morphisms between concrete systems actually are (for example, behavior-preserving refactors or schema migrations) and verifying naturality of the unit and counit.

## 3. Mapping Lawvere onto CUE and `F ⊣ U ⊣ γ`

Lawvere (1969) connects three domains through adjunctions: **Formal** (syntax, derivations), **Theories** (invariant structures), and **Conceptual** (models, interpretations). Enamel organizes its co-generation loop around a triple adjunction with deterministic extraction `U` in the center:

```text
         F  (free generation, left adjoint)
  Spec ─────────────────────────────────────▶ Sys
  Spec ◀───────────────────────────────────── Sys
         U  (extraction / forgetful, center)
  Spec ─────────────────────────────────────▶ P(Sys)
         γ  (concretization, right adjoint)

  Triple structure:   F ⊣ U ⊣ γ
```

| Lawvere | CUE | Enamel (`F ⊣ U ⊣ γ`) |
| --- | --- | --- |
| Formal syntax | `.cue` constraints and schemas | Authored intent `I` and policies `P` |
| Theory / invariants | Unified value lattice `(V, ⊑, ⊓, ⊥, ⊤)` | Symbolic envelope `E = O ⊓ I ⊓ P` |
| Conceptual models | Concrete valid configurations | Real systems `s ∈ Sys` |
| Forgetful / structure `U` | Evaluation / projection | Deterministic adapter `U(s)` (`enamel extract`) |
| Free construction `F` | Not native (breaks under `\|`) | Stub/initial-model generation (Horn fragment only) |
| Concretization `γ` | Set of values subsumed by `c` | Accepted system space `γ(c) = {s \| U(s) ⊑ c}` (`cue vet`, `enamel subsume`) |

Why the triple structure matters operationally:

- **Where `F` exists** (equational / Horn fragments), `F(c)` yields the unique least model, and `U` preserves both meets and joins (`U_preserves_meets_and_joins`).
- **Once disjunction (`|`) enters**, multiple minimal models exist and no initial model exists (`no_initial_model`). `F` disappears, so generation becomes exploratory (an LLM or human proposes candidates).
- **`U ⊣ γ` survives unconditionally.** Validation stays deterministic and compositional: `γ(c₁ & c₂) = γ(c₁) ∩ γ(c₂)` (subject to concreteness on constrained paths under `cue vet`; see [Limits of the formal model](formal-limits.md)). An arbitrary stochastic proposer paired with `validate(c, s)` is provably sound (`cogeneration_sound`).

## 4. Galois Connections and the CUE Refinement Lattice

In Lawvere's view, classical Galois connections between theories `T` and model classes `M` are antitone adjunctions:

```text
T₁ ⊆ T₂   ⟹   Models(T₂) ⊆ Models(T₁)
T ⊆ Th(M) ⟺   M ⊆ Models(T)
```

Adding axioms shrinks the set of models; enlarging the set of models shrinks the set of shared invariants.

In CUE, unification (`&`) is the meet `⊓` of the information order `⊑`: more constraints mean a smaller (more specific) value below in the lattice. `api ⊑ #Production ⊑ #Service` corresponds to `Models(api) ⊆ Models(#Production) ⊆ Models(#Service)`.

```cue
#Service: {
	name:     string
	port:     int & >=1 & <=65535
	protocol: "http" | "https"
}

// Adding constraints narrows the accepted model space (antitone Galois order).
#Production: #Service & {
	port:     8080
	protocol: "https"
}

// Concrete specialization: api ⊑ #Production ⊑ #Service.
api: #Production & {
	name: "api"
}

// Envelope composition: E = O ⊓ I ⊓ P (order-independent meet).
_observed: {name: "api", port: 8080, protocol: "https"}
_intent:   #Service & {protocol: "https"}
_policy:   {port: >=1024}

envelope: _observed & _intent & _policy
```

Operational note: `enamel subsume` tests this order (`new ⊑ old` vs. `old ⊑ new`) across git revisions to detect when a change loosens a constraint (silently widening `γ(c)`).

Caveat: CUE computes meets (`&`) and checks subsumption, but it does not automatically compute the full semantic closure `Th(Models(T))` of an arbitrary logical theory.

## 5. Products, Exponentials, and Why CUE Stops Before Functions

Lawvere showed that Cartesian Closed Categories (CCCs) unify algebra, logic, and functional programming through two adjunctions:

1. **Products (`Δ ⊣ ×`):** `Hom(X, A × B) ≅ Hom(X, A) × Hom(X, B)`, corresponding to logical conjunction `A ∧ B`.
2. **Exponentials (`A × (-) ⊣ (-)^A`):** `Hom(A × X, Y) ≅ Hom(X, Y^A)`, corresponding to currying and implication `A ⇒ B`.

### Products vs. CUE meet

Struct composition and `&` mirror logical conjunction cleanly:

```cue
#Person: {
	name: string
	age:  int & >=0
}

#Employee: {
	person:  #Person
	company: string
}

emp: #Employee & {
	person: {
		name: "Ada"
		age:  36
	}
	company: "Example"
}
```

Still, categorical product (defined by a universal property on morphisms) and CUE's meet `&` (defined by greatest lower bound in the subsumption order) coincide only inside a preorder/poset reading.

### Exponentials: why CUE intentionally omits first-class functions

CUE does not have lambda abstractions or function types `A -> B`. You can reify a function's *signature* or *graph* as data:

```cue
#Input: {
	length: int & >=0
	value:  string
}

#PredicateObservation: {
	input:  #Input
	output: bool
}

sampleCheck: #PredicateObservation & {
	input: {
		length: 3
		value:  "abc"
	}
	output: true
}
```

Omitting general functions is deliberate: it keeps CUE evaluation terminating, confluent, and order-independent. Currying and effectful computation belong in a host programming language, not inside the constraint lattice.

## 6. Quantifiers as Adjoints to Substitution: Hyperdoctrines

Lawvere's deepest contribution for logical systems is the **hyperdoctrine** (1969, 1970): a functor `P : C^op -> Pos` assigning to each context `Γ` a poset (or category) of predicates `P(Γ)`.

Every context morphism (substitution) `f : Γ -> Δ` induces a **reindexing** map going backwards:

```text
f* : P(Δ) -> P(Γ)       where   f*(Q)(x) = Q(f(x))
```

Quantifiers are then uniquely determined as the **left and right adjoints to substitution**:

```text
∃_f  ⊣  f*  ⊣  ∀_f

∃_f(P) ≤ Q   ⟺   P ≤ f*(Q)
f*(Q)  ≤ P   ⟺   Q ≤ ∀_f(P)
```

Notice the structural echo: `∃_f ⊣ f* ⊣ ∀_f` is itself a **triple adjunction** with a deterministic pullback/substitution in the middle, an existential left adjoint, and a universal right adjoint.

### Reindexing (`f*`) in CUE

Given a predicate `P(y) := y > 0` and a map `f(n) = n + 1`, the pullback `f*(P)(n)` is `n + 1 > 0` (i.e. `n > -1`). In CUE, binding the image and constraining it encodes the substituted fiber:

```cue
#Positive: int & >0

// Pullback of #Positive along f(n) = n + 1.
#ShiftedPositive: {
	n:       int
	shifted: n + 1
	shifted: #Positive
}

// n = 0 is not #Positive, but satisfies f*(#Positive) because 0 + 1 = 1 > 0.
witness: #ShiftedPositive & {n: 0}
```

### Finite existential (`∃_f`) and universal (`∀_f`) projections in CUE

Over an explicitly enumerated finite domain, CUE comprehensions can materialize both an existential projection (at least one witness) and a universal check (every element satisfies the predicate):

```cue
import "list"

#PersonId:    "alice" | "bob" | "carol"
#CountryCode: "FR" | "DE"

#Residence: {
	person:  #PersonId
	country: #CountryCode
}

residences: [...#Residence] & [
	{person: "alice", country: "FR"},
	{person: "bob", country: "FR"},
]

// Existential projection ∃_person. LivesIn(person, country):
// countries with at least one resident witness.
residentsByCountry: {
	for c in ["FR", "DE"] {
		(c): [for r in residences if r.country == c {r.person}]
	}
}

#HasResident: {
	country:   #CountryCode
	residents: [...#PersonId] & list.MinItems(1)
}

franceHasResident: #HasResident & {
	country:   "FR"
	residents: residentsByCountry.FR
}

// Universal check ∀_r ∈ residences. r.country == "FR":
// every recorded residence satisfies the target constraint.
allInFrance: [for r in residences {r & {country: "FR"}}]
```

### Honest boundary: what CUE does not give you

CUE gives you:

- A concrete fiber lattice `P(Γ)` for each schema/context `Γ`.
- Explicit substitution via field references and expressions.
- Materialized existential/universal checks over **finite** closed collections.

CUE does **not** natively provide:

- General `∃_f` or `∀_f` over infinite domains (such as all `int` or all valid configurations of an open graph).
- Automatic verification of hyperdoctrine coherence laws (Beck-Chevalley condition, Frobenius reciprocity).
- Inductive elimination / initial-algebra recursion (unlike Rocq `Inductive` or Lean 4 `inductive`).

## 7. Separating Constraints from Computation

Trying to force effectful workflows (prompting an LLM, querying an API, checkpointing human approval) into CUE breaks the properties that make CUE valuable (confluence, determinism, zero side effects). Separating the layers resolves the tension:

| Layer | System | Primary Abstraction | Question Answered |
| --- | --- | --- | --- |
| Foundation | Lawvere | Categories, functors, adjunctions | Which constructions are universally equivalent? |
| Envelope | CUE / Enamel | Constraint lattice `(V, ⊑, ⊓, ⊥, ⊤)` and `F ⊣ U ⊣ γ` | What is observed, compatible, or permitted? |
| Computation | Algebraic Effects (e.g. Kyo) | Typed effects and composable handlers (`A < S`) | How do we execute, sample, cache, or ask? |
| Behavioral proof | Rocq / Lean 4 | Dependent types and machine-checked proofs | Does a critical kernel obey a behavioral law? |
| World | Runtime / Git / Services | Concrete state and observable transitions | What actually exists and runs? |

Important precision: an adjunction is **not** an algebraic effect. Every adjunction `F ⊣ U` induces a monad `T = U ∘ F` (and comonad `W = F ∘ U`), which is one mathematical bridge to effect systems and free monads, but the effect layer handles operational interpretation (LLM sampler vs. deterministic evaluator vs. human review) while CUE holds the declarative boundary that accepts or rejects the result. Each guarantee stays in the simplest, most inspectable layer that earns its keep.

## 8. Open Research Directions

To move from conceptual correspondence to a formal Lawvere-style architecture for CUE and Enamel:

1. **Define a constraint doctrine `P : C^op -> Pos` explicitly.** Identify the base category `C` of configuration contexts and substitutions (package imports, schema refinements, projections), verify that reindexing `f*` is monotone, and characterize which projections admit `∃_f` or `∀_f` in CUE.
2. **Lift `F ⊣ U ⊣ γ` beyond preorders.** Define morphisms in `Sys` (e.g. behavioral refinements or schema-preserving refactors) and check whether `U` is functorial with respect to system evolution, not only static snapshots.
3. **Formalize the failure modes of `F` in CUE.** Extend `rocq/` and `lean/` from propositional disjunction to CUE's open/closed structs, defaults (`*a | b`), and numeric bounds, pinpointing the exact sub-fragment where free generation `F` exists.
4. **Connect `enamel subsume` to doctrine morphisms.** Treat a change request as a candidate morphism in the constraint doctrine: tightening (`new ⊑ old`) preserves all prior guarantees; loosening (`old ⊑ new`) requires explicit human governance.

## References

- F. William Lawvere, *Functorial Semantics of Algebraic Theories*, PNAS, 1963.
- F. William Lawvere, *Adjointness in Foundations*, *Dialectica* 23(3/4), 1969.
- F. William Lawvere, *Equality in Hyperdoctrines and Comprehension Schema as an Adjoint Functor*, AMS, 1970.
- Peter Naur, *Programming as Theory Building*, *The Computer Journal*, 1985.
- Patrick Cousot and Radhia Cousot, *Abstract Interpretation: A Unified Lattice Model for Static Analysis of Programs by Construction or Approximation of Fixpoints*, POPL, 1977.
- [Adjunctions](adjunctions.md), [Limits of the formal model](formal-limits.md), [`rocq/`](../rocq/), and [`lean/`](../lean/).
