# Pronto and Enamel: closed-world vs. open-world CUE lattices

[Pronto](https://github.com/bonisoft3/pronto) is an independent system built around a remarkably similar core bet: using [CUE](https://cuelang.org/)'s order-free constraint lattice to give LLMs a deterministic structural boundary, backed by a machine-checked formal model (Lean 4 in Pronto; Rocq in Enamel).

Comparing the two sharpens where Enamel sits and highlights concrete mechanics worth adopting.

## The structural split

Both projects treat CUE unification as an invariant substrate where cross-cutting contradictions surface mechanically rather than through prose review. They diverge on stack ownership.

- **Pronto is closed-world and greenfield.** It defines a programming language and virtual target (`mecha`, `omnishell`) composed of pure algebras: relational storage, incremental view maintenance (IVM), pure functions (Jessie), and XState statecharts. `program.cue` *is* the program; it exports the configuration and schema that drive the runtime, deleting ad-hoc stitching between subsystems.
- **Enamel is open-world and brownfield.** It does not own the runtime or restrict the implementation language. Instead, adapters project reachable symbols from existing polyglot systems into CUE observations, riveting intent and implementation together while leaving an open expression space between rivets.

Pronto trades language freedom for end-to-end architectural guarantees (including automated statechart walks and time-travel replay). Enamel trades runtime ownership for applicability to arbitrary existing codebases, accepting partiality and explicit trust boundaries as first-class properties.

## Ideas worth borrowing

### 1. Checked ID bijections ("design sourcemaps")

Pronto assigns stable IDs to every box and arrow in its intermediate design document (`ir.html`), references those IDs in `program.cue`, and enforces a bijection between the two. Design documents and constraints cannot silently drift apart.

For Enamel, an analogous bijection or coverage check between authored CUE constraints and observed adapter symbols would catch vacuous rules whenever a symbol is renamed, moved, or omitted by an adapter—complementing the concreteness requirement established in [Limits of the formal model](formal-limits.md).

### 2. Typed effect levels for boundaries (Level 0–4)

Outside its pure subset, Pronto requires every escape hatch to declare an effect level:

- **Level 0 (Projection):** pure derivation from inputs.
- **Level 1 (Ephemeral):** local state under a single writer.
- **Level 2 (Compensable):** speculative updates that can be withdrawn.
- **Level 3 (Replicated):** transactional or convergent shared state.
- **Level 4 (External):** durable side effects on external systems.

Enamel does not restrict code to pure subsets, but adopting a similar effect taxonomy inside adapter contracts and service port metadata would turn translucency—what a component can mutate or leak—into checkable CUE facts rather than prose comments.

### 3. Domain-agnostic CUE policy packs

A large share of Pronto's verification leverage comes from app-independent checks: unreachable statechart nodes, dropped error handlers, type mismatches across boundaries, and UI contrast/accessibility checks.

Enamel can ship reusable, adapter-agnostic policy packs that apply before a team writes domain rules: acyclic layer dependencies, no orphan ports, concreteness enforcement on constrained paths, and zero unproven axioms in Rocq proof evidence (as demonstrated in [`examples/rocq-cue/`](../examples/rocq-cue/)).

### 4. Differential testing against the formal model

Pronto's [`LEAN.md`](https://github.com/bonisoft3/pronto/blob/main/LEAN.md) pairs its Lean 4 proof with a reference engine and plans differential testing against the production runtime to close the gap between what is proved and what runs.

In Enamel, the same discipline applies directly to the CLI: differentially testing `enamel`'s actual CUE evaluation (`cue vet` compatibility and subsumption gates) against the laws proved in [`rocq/Limits.v`](../rocq/Limits.v) on synthetic CUE cases.

### 5. Machine-readable `llms.txt`

Pronto exposes its contract grammar and truth tables in a root `llms.txt` tailored for agents. A compact `llms.txt` in Enamel—documenting the adapter output shape, CLI JSON schema, and the governance rule against editing generated observations or silently weakening constraints—would give agents a single deterministic entry point.

## Where Enamel deliberately differs

- **No runtime ownership:** Enamel will not prescribe a single execution substrate or pure-only subset; its value is riveting heterogeneous, already-running systems.
- **Human-owned specification boundary:** Pronto aims to dispense with human code review entirely. Enamel keeps human review explicit at the specification, adapter-contract, and constraint-relaxation boundaries (see [Rocq integration](rocq.md)).
