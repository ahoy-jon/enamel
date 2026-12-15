package order.data

import order.domain.Order

class OrderRepository:
  private var store: Map[String, Order] = Map.empty

  def findById(id: String): Option[Order] =
    store.get(id)

  def save(order: Order): Unit =
    store = store.updated(order.id, order)
