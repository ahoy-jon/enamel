//> using scala 3.8.3
package shop.infra

// Typed resource markers representing the topology nodes (stores, channels, externals).
// Calling read/write/publish/consume/call on them leaves a typed AST edge in .tasty
// with exact source file and line evidence.
trait Store:
  def read(key: String): Option[String]
  def write(key: String, value: String): Unit

trait Channel:
  def publish(event: String): Unit
  def consume(handler: String => Unit): Unit

trait External:
  def call(payload: String): String

final class OrdersDb extends Store:
  def read(key: String): Option[String] = None
  def write(key: String, value: String): Unit = ()

final class InvoicesDb extends Store:
  def read(key: String): Option[String] = None
  def write(key: String, value: String): Unit = ()

final class OrderPlaced extends Channel:
  def publish(event: String): Unit = ()
  def consume(handler: String => Unit): Unit = ()

final class PayGateway extends External:
  def call(payload: String): String = s"ok:$payload"
