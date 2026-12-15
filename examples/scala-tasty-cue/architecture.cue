package envelope

// Human-owned layered dependency policy checked against typed TASTy references.
// Each list is the complete set of permitted cross-class references in `order.*`.
// Notice that `OrderEndpoint` never imports `Order` explicitly, yet TASTy sees
// the typed reference through pattern matching on `OrderService.markPaid`.
// Making `OrderEndpoint` call `OrderRepository` directly triggers a CUE conflict.
architecture: {
	allowedReferences: {
		"order.domain.OrderStatus":   []
		"order.domain.Order":         ["order.domain.OrderStatus"]
		"order.data.OrderRepository": ["order.domain.Order"]
		"order.service.OrderService": [
			"order.data.OrderRepository",
			"order.domain.Order",
			"order.domain.OrderStatus",
		]
		"order.api.OrderEndpoint": [
			"order.domain.Order",
			"order.service.OrderService",
		]
	}
}
