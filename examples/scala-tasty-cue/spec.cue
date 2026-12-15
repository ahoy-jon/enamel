package envelope

// intent is the deliberately small, human-owned contract. Method bodies are
// outside this contract; only domain record shapes and public method signatures
// are pinned here.
intent: {
	records: {
		"order.domain.Order": {
			kind: "case_class"
			fields: close({
				id:          "String"
				customerId:  "String"
				amountCents: "Long"
				status:      "OrderStatus"
			})
		}
		"order.domain.OrderStatus": {
			kind:  "enum"
			cases: ["Cancelled", "Paid", "Pending", "Shipped"]
		}
	}
	methods: {
		"order.data.OrderRepository": {
			findById: {
				parameters: close({id: "String"})
				return:     "Option[Order]"
			}
			save: {
				parameters: close({order: "Order"})
				return:     "Unit"
			}
		}
		"order.service.OrderService": {
			markPaid: {
				parameters: close({id: "String"})
				return:     "Either[String, Order]"
			}
		}
		"order.api.OrderEndpoint": {
			postPay: {
				parameters: close({id: "String"})
				return:     "String"
			}
		}
	}
}
