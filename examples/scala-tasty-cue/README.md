# Scala 3 TASTy -> CUE Envelope

A minimal, runnable Scala 3 example powered by [`scala-cli`](https://scala-cli.virtuslab.org/) and `scala3-tasty-inspector`.

Instead of parsing source text or relying on `import` statements, the adapter inspects the **compiled `.tasty` trees** emitted by `scalac` and projects three kinds of compiler-verified symbols into CUE:

1. **Domain records and ADTs (`observation.records`):** `case class` fields and `enum` cases (`Order`, `OrderStatus`).
2. **Public method signatures (`observation.methods`):** parameter types and return types across `OrderRepository`, `OrderService`, and `OrderEndpoint`.
3. **Typed cross-class references (`observation.references`):** every `order.*` class referenced inside each class's typed AST (constructor parameters, types, and method bodies). Notice that `OrderEndpoint.scala` never imports `order.domain.Order`, yet TASTy observes the typed reference through pattern matching on `OrderService.markPaid`.

## Layout

```text
examples/scala-tasty-cue/
  src/
    domain/Order.scala           OrderStatus enum + Order case class
    data/OrderRepository.scala   in-memory repository
    service/OrderService.scala   business logic (markPaid)
    api/OrderEndpoint.scala      endpoint delegating to OrderService
  tools/extract.scala            scala-cli TASTy inspector -> extract.gen.cue
  extract.gen.cue                generated observation (never hand-edited)
  spec.cue                       human-owned contract on records & methods
  architecture.cue               human-owned layered dependency policy
  rules.cue                      closed schemas + unification (conforms)
  enamel/enamel.cue              declarative generator contract
  enamel/fs/fs.cue               filesystem membrane
```

## Run it

With `scala-cli` and `cue` installed:

```sh
cd examples/scala-tasty-cue
mise run check
# or without mise:
scala-cli compile -d .out src
scala-cli run tools/extract.scala -- .out extract.gen.cue
cue fmt extract.gen.cue
cue vet -c .
```

## Try breaking the envelope

1. **Violate the layered architecture:** pass `repo: OrderRepository` into `OrderEndpoint` (or instantiate it in `postPay`) and run `mise run check`. `cue vet` rejects the unexpected `order.data.OrderRepository` edge in `conforms.references."order.api.OrderEndpoint".targets`.
2. **Drift an ADT or signature:** remove `Cancelled` from `OrderStatus` or change `OrderService.markPaid` to return `Option[Order]`, then run `mise run check`. CUE pinpoints the exact conflicting conjuncts between `spec.cue` and `extract.gen.cue`.
