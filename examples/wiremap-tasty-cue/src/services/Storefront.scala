package shop.services

class Storefront(checkout: Checkout):
  def submit(orderId: String, amount: String): String =
    checkout.placeOrder(orderId, amount)
