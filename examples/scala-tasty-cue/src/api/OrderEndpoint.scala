package order.api

import order.service.OrderService

class OrderEndpoint(service: OrderService):
  def postPay(id: String): String =
    service.markPaid(id) match
      case Left(err)    => s"400: $err"
      case Right(order) => s"200: ${order.id} -> ${order.status}"
