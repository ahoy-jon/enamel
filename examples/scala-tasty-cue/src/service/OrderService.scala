package order.service

import order.data.OrderRepository
import order.domain.{Order, OrderStatus}

class OrderService(repo: OrderRepository):
  def markPaid(id: String): Either[String, Order] =
    repo.findById(id) match
      case None => Left(s"order not found: $id")
      case Some(order) if order.status != OrderStatus.Pending =>
        Left(s"order $id is ${order.status}, expected Pending")
      case Some(order) =>
        val paid = order.copy(status = OrderStatus.Paid)
        repo.save(paid)
        Right(paid)
