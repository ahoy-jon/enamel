package shop.services

import shop.infra.{InvoicesDb, OrderPlaced, OrdersDb}

class Billing(
    ordersDb: OrdersDb,
    invoicesDb: InvoicesDb,
    orderPlaced: OrderPlaced
):
  def start(): Unit =
    orderPlaced.consume { orderId =>
      val order = ordersDb.read(orderId).getOrElse("unknown")
      invoicesDb.write(s"inv-$orderId", order)
    }

  def invoice(orderId: String): String =
    val order = ordersDb.read(orderId).getOrElse("unknown")
    invoicesDb.write(s"inv-$orderId", order)
    s"inv-$orderId"
