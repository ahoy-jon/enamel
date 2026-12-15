package wiremap

// Human-owned team / bounded-context groups, matching Wiremap's shop example.
groups: {
	orders: [
		"checkout",
		"orders-db",
		"storefront",
	]
	payments: [
		"billing",
		"invoices-db",
	]
}
