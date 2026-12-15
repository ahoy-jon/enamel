package wiremap

import "list"

#NodeKind: "service" | "store" | "channel" | "external"
#EdgeKind: "call" | "read" | "write" | "publish" | "consume"

#NodeEvidence: {
	file: string & !=""
	line: int & >0
}

#EdgeEvidence: {
	file: string & !=""
	line: int & >0
	via:  string & !=""
}

#Node: {
	kind:     #NodeKind
	tech:     string & !=""
	evidence: #NodeEvidence
}

#Edge: {
	from:     string & !=""
	kind:     #EdgeKind
	to:       string & !=""
	evidence: #EdgeEvidence
}

#Observation: {
	nodes: [string]: #Node
	edges: [...#Edge]
}

observation: #Observation

// Wiremap-style architecture rules evaluated deterministically over TASTy facts.
// Each rule collects offending edges (carrying exact file:line evidence) and
// unifies with [] so any violation fails `cue vet` loudly with provenance.
rules: {
	// rule no call to any external except from checkout
	noCallToExternalExceptCheckout: [
		for e in observation.edges
		if e.kind == "call" && observation.nodes[e.to].kind == "external" && e.from != "checkout" {e},
	] & []

	// rule no edge from storefront to any store
	noEdgeFromStorefrontToAnyStore: [
		for e in observation.edges
		if e.from == "storefront" && observation.nodes[e.to].kind == "store" {e},
	] & []

	// rule no publish to order-placed except from checkout
	noPublishToOrderPlacedExceptCheckout: [
		for e in observation.edges
		if e.kind == "publish" && e.to == "order-placed" && e.from != "checkout" {e},
	] & []

	// rule no read from group orders to invoices-db
	noReadFromOrdersToInvoicesDb: [
		for e in observation.edges
		if e.kind == "read" && list.Contains(groups.orders, e.from) && e.to == "invoices-db" {e},
	] & []

	// rule no write to invoices-db except from group payments
	noWriteToInvoicesDbExceptPayments: [
		for e in observation.edges
		if e.kind == "write" && e.to == "invoices-db" && !list.Contains(groups.payments, e.from) {e},
	] & []
}
