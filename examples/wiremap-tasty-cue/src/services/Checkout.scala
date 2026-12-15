package shop.services

import shop.infra.{OrderPlaced, OrdersDb, PayGateway}

class Checkout(
    billing: Billing,
    ordersDb: OrdersDb,
    orderPlaced: OrderPlaced,
    payGateway: PayGateway
):
  def placeOrder(orderId: String, amount: String): String =
    val receipt = payGateway.call(s"$orderId:$amount")
    ordersDb.write(orderId, receipt)
    orderPlaced.publish(orderId)
    billing.invoice(orderId)
