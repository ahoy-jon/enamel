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
