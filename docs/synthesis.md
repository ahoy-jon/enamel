# Enamel: synthesis

Enamel is a translucent semantic harness for agentic generation. It exposes the structure, relationships, constraints, and intent of a system in a form that agents can use to generate and evolve it coherently.

> Riveting projections of hidden knowledge with symbols drawn from existing code and other unaltered artifacts.

Much of the knowledge of a real system (its runtime behavior, human intent, and cross-system invariants) remains hidden across people and artifacts rather than living in any single representation. Rather than asking an agent to reconstruct a system's logic from source code and scattered artifacts, or forcing existing systems into a new runtime, Enamel extracts partial projections from existing code and unaltered artifacts and rivets them together in CUE. This dodges the problem of semantic equivalence across programming languages and artifacts: soldering requires planes to be prepared and fitted first, whereas riveting is more indulgent and joins heterogeneous, unaltered artifacts as they are. That structured semantic space constrains exploration while leaving room for implementation choices, making the system's underlying logic available to generation without requiring every decision to be prescribed upfront.

Enamel is coherent with Peter Naur's *Programming as Theory Building*: both recognise that software evolution depends on understanding the system, not merely manipulating its code. Enamel explores how this understanding can become an explicit, machine-usable substrate for agentic work.

> Make system meaning available to generation, so that generated changes remain consistent with the system they extend.

## Knowledge base: a complementary perspective

The knowledge-base dimension extends the same approach beyond program structure to organisational and domain knowledge. A shared semantic substrate could unify information from different sources, validate consistency, and expose reliable context to agents.

This is a complementary application of the underlying idea, rather than the primary definition of Enamel.

## Positioning

Enamel is complementary to work on agent interfaces and execution harnesses; it bounds a different layer.

- **Agent interfaces and capability harnesses** structure how an agent acts: typed generation, effect composition, and branching search (as in [Kyo-AI](https://getkyo.io/)), tracked capability safety (as in [TACIT](https://github.com/lampepfl/tacit)), or container-based interaction models.
- **Symbolic envelopes (Enamel)** structure what the target system must satisfy: deterministic observations extracted across polyglot artifacts, unified with human-authored constraints and policies in CUE.

An agent interface governs *how* candidates are produced and what the agent may touch; a symbolic envelope governs *which* resulting system states are admissible. The two compose directly: an agent may explore, branch, and propose changes through any typed or capability-checked interface, while Enamel remains the independent, deterministic boundary that accepts or rejects the outcome.
