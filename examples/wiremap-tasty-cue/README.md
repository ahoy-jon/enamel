# Wiremap-style Architecture Graph from Scala 3 TASTy

Inspired by [Wiremap](https://github.com/ghostdogpr/wiremap) (evidence-backed architecture graphs with negative rules over nodes, edges, and team groups), implemented as a deterministic `scala-cli` TASTy adapter projecting into CUE.

## How it relates to Wiremap

In Wiremap, an agent writes `wiremap/model.txt` and `wiremap/evidence.txt` (linking every node and edge to a line of source code) and `wiremap check` verifies that those anchors still exist and that architecture rules hold.

Here, the Scala 3 compiler's `.tasty` trees supply the model and the anchors mechanically:

- **Nodes (`observation.nodes`):** `service`, `store`, `channel`, and `external` classes (`storefront`, `checkout`, `billing`, `orders-db`, `invoices-db`, `order-placed`, `pay-gateway`), each carrying compiler-emitted `{file, line}` evidence.
- **Edges (`observation.edges`):** typed `call`, `read`, `write`, `publish`, and `consume` interactions extracted from method bodies, each carrying `{file, line, via}` evidence.
- **Groups (`groups.cue`):** human-owned team boundaries (`orders` and `payments`).
- **Negative architecture rules (`rules.cue`):** Wiremap's shop rules expressed in CUE:
  - `noCallToExternalExceptCheckout`: no `call` to any `external` except from `checkout`
  - `noEdgeFromStorefrontToAnyStore`: no edge from `storefront` to any `store`
  - `noPublishToOrderPlacedExceptCheckout`: no `publish` to `order-placed` except from `checkout`
  - `noReadFromOrdersToInvoicesDb`: no `read` from group `orders` to `invoices-db`
  - `noWriteToInvoicesDbExceptPayments`: no `write` to `invoices-db` except from group `payments`

## Run it

With `scala-cli` and `cue` installed:

```sh
cd examples/wiremap-tasty-cue
mise run check
# or without mise:
scala-cli compile -d .out src
scala-cli run tools/extract.scala -- .out wiremap.gen.cue
cue fmt wiremap.gen.cue
cue vet -c .
```

## Try breaking a rule

1. Inject `ordersDb: OrdersDb` into `Storefront` and call `ordersDb.read(orderId)` inside `submit`. Run `mise run check`: `rules.noEdgeFromStorefrontToAnyStore` fails and prints the exact offending edge with `services/Storefront.scala:<line>`.
2. Make `Checkout` call `invoicesDb.write(...)`. Run `mise run check`: `rules.noWriteToInvoicesDbExceptPayments` rejects the write because `checkout` belongs to `groups.orders`, not `groups.payments`.
