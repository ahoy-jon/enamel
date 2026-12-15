# Co-generation

Enamel turns generation around. This page explains that inversion, the role
of an LLM in it, and why the approach gives up semantic equivalence on purpose.

## From generation to co-generation

In plain generation, the specification drives the code: a model and a
template produce files. The specification is the source; the code follows.

Co-generation inverts that control loop. The "co" is used as in category
theory, where it marks the arrows pointing the other way:

1. Anyone writes or changes the code: a person, an agent, or a generator.
2. An adapter extracts the code back into CUE as an observation.
3. The specification drives the rules. Rules unify with the observation, and
   `cue vet` accepts the change or reports an explicit conflict.
4. The change is fixed and observed again until the observation satisfies
   the rules, or until the loop reaches its explicit limit.

The specification does not produce the code directly. It produces the
constraints that the code must satisfy. Generation becomes a search for a
program whose observation satisfies those constraints. In the
[adjunctions](adjunctions.md), this is the path through `U` (extraction) and
`γ` (concretization), rather than through `F` (free generation).

A review then reads the change of the observation, not only the change of
the code.

## The deterministic loop and the stochastic search

An LLM has two different jobs in Enamel:

- **It builds and maintains the loop.** It can write adapters, rules, and
  configuration. The loop itself is deterministic: the same input gives the
  same observation, and the same observation gives the same verdict.
- **It proposes candidates.** Finding a new version of the program that
  satisfies the constraints is a search, and that search often uses
  stochastic resources such as an LLM.

The two jobs must stay separate. A candidate is accepted because its
observation unifies with the envelope, not because the model that produced it
says so. The model is a sampler outside the trusted path.

## Why give up semantic equivalence

### Behaviour is not decidable

Rice's theorem states that every non-trivial property of a program's
behaviour is undecidable. No tool can decide, in general, that two programs
are semantically equivalent or that a program meets a behavioural
specification. The halting problem is one case of it.

Enamel does not ask questions about behaviour. It asks questions about a
finite projection of the system:

- An adapter observes a chosen slice, such as modules, imports, signatures,
  or written tables. The adapter contract requires that extraction terminates
  and is deterministic.
- CUE is designed not to be Turing-complete. Whether an observation unifies
  with the constraints therefore always gets an answer.

The price is explicit: Enamel establishes only what the projection observes.
This is the trade of abstract interpretation, a deliberately simplified
representation, with its limits written in the adapter contract.

### A common expression space

Gödel's incompleteness theorems give a second framing. A consistent formal
system that is expressive enough contains true statements that it cannot
prove inside itself.

Enamel does not try to prove everything inside the language of the program.
It lets go of semantic equivalence and projects each system into a common
expression space, CUE. In that space, statements that no single system can
make about itself become possible to state and check:

- relations between systems, such as a service and its database schema;
- constraints shared by several systems; and
- drift between the intended specification and the observed code.

This is a framing, not a formal application of the theorem: CUE does not
escape incompleteness, and it gains its decidability by being less
expressive. The gain is a place where independent observations meet. Where a
behavioural property must be proved, Enamel can be paired with a theorem
prover; see [Rocq integration](rocq.md).

## Example: splitting a large change

Splitting a large pull request into smaller parts that are each valid looks
like an undecidable problem. It is decidable on the projection:

- A part is a set of changed facts and the rules that they touch. A part is
  valid when the base revision plus that part alone satisfies the envelope.
- The parts are subsets of a finite set of changes, so the search space is
  finite. A greedy cut is enough in practice: cut along the connected
  components of the dependency graph, check each part alone, and merge two
  parts when one fails without the other.
- The loop has an explicit limit, and "cannot split" is a valid result.
- Constraint changes that only narrow the accepted set can land before the
  code that satisfies them. This follows from monotonicity, not from search.

Each part is independently checkable. It is not proved correct: the check
covers what the adapters observe, and nothing more.

## Accretion is coordination-free

The meet `&` of CUE is associative, commutative, and idempotent. Constraints can arrive in any order, from any source, any number of times, and the resulting envelope is identical:

```cue
envelopeA:    {port: >0} & {port: <65536} & {port: 8080}
envelopeB:    {port: 8080} & {port: >0} & {port: <65536} & {port: >0}
sameEnvelope: envelopeA & envelopeB & {port: 8080}
```

- **Dual of CRDTs:** CRDTs converge without coordination because their merge is a join in a join-semilattice. An Enamel envelope is the dual, a meet in a meet-semilattice, with the same convergence property.
- **CALM theorem:** Hellerstein and Alvaro's CALM theorem states in general that a program has a consistent, coordination-free implementation if and only if it is monotone.
- **Parallel authorship:** Two agents or two teams can add constraints in parallel, in separate pull requests. The envelope does not depend on merge order. A conflict reported by `cue vet` is a conflict of meaning, never an artifact of arrival order.

## Naur's theory, made testable

Peter Naur (*Programming as Theory Building*, 1985) gives three tests that a programmer holds the theory of a program. Each test corresponds to a concrete Enamel artifact:

1. **Explain how the solution maps to the world.** Deterministic extraction (`U(s)`): observations of the real system emitted as `*.gen.cue` next to the authored intent.
2. **Justify each part.** Constraint provenance (`enamel where` and `enamel explain`): every rule has a file and a line, and a conflict names both sides.
3. **Respond to a demand for modification.** A computation: a new demand is a new constraint, and the meet `&` computes the impact at once.

The lattice carries the consequences of the theory, not the choice of which constraints to write. That choice stays with people, while leaving a trace that a machine can check.

## Prior art

Ideas Enamel builds on (not new):

- **Stochastic generator with a deterministic oracle:** GenProg, fuzzing, AlphaCode, LLM proof search checked by a proof-assistant kernel.
- **Synthesizer with counterexample-guided refinement:** CEGIS (Sketch).
- **Facts extracted from code and checked against a model:** software reflexion models, CodeQL.
- **Multiple partial views kept consistent:** Viewpoints (*Making inconsistency respectable*).
- **Propagator networks over partial information:** Radul and Sussman (*The Art of the Propagator*).
- **Convergence of real systems to a declared state:** CFEngine, Kubernetes reconciliation, Terraform plan and apply.

What Enamel combines differently:

- The object of the check is the **consistency of several heterogeneous systems** across languages and unaltered artifacts, not one artifact against one specification.
- The envelope is a **coordination-free accretion**: a meet of constraints from several sources, in any order.
- The same loop runs on code (LSP, AST, compiler APIs), on live systems (database schemas, traces), and on formal proof evidence (`Print Assumptions`).
- The structural reason for the split between generation and validation is made explicit and machine-checked (`rocq/`, `lean/`): validation sits on the right adjoint `γ` and composes under meet, whereas free generation `F` gives at most the least system in Horn-like fragments and disappears under disjunction.

### References

- Peter Naur, *Programming as Theory Building*, *The Computer Journal*, 1985.
- Patrick Cousot and Radhia Cousot, *Abstract Interpretation*, POPL, 1977.
- Joseph Goguen and Rod Burstall, *Institutions: Abstract Model Theory for Specification and Programming*, JACM, 1992.
- Joseph Goguen, James Thatcher, Eric Wagner, and Jesse Wright, *Initial Algebra Semantics and Continuous Algebras*, JACM, 1977.
- Rod Burstall and Joseph Goguen, *Putting Theories Together to Make Specifications*, IJCAI, 1977.
- Marc Shapiro, Nuno Preguiça, Carlos Baquero, and Marek Zawirski, *Conflict-Free Replicated Data Types*, 2011.
- Joseph M. Hellerstein and Peter Alvaro, *Keeping CALM: When Distributed Consistency Is Easy*, CACM, 2020.
- Alexey Radul and Gerald Jay Sussman, *The Art of the Propagator*, 2009.
