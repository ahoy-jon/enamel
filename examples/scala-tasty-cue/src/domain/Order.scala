//> using scala 3.8.3
package order.domain

enum OrderStatus:
  case Pending, Paid, Shipped, Cancelled

final case class Order(
    id: String,
    customerId: String,
    amountCents: Long,
    status: OrderStatus
)
