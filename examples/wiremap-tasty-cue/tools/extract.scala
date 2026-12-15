//> using scala 3.8.3
//> using dep org.scala-lang::scala3-tasty-inspector:3.8.3

import java.nio.file.{Files, Path, Paths}
import scala.collection.immutable.SortedMap
import scala.collection.mutable
import scala.jdk.StreamConverters.*
import scala.quoted.*
import scala.tasty.inspector.*

// Wiremap-inspired TASTy adapter: extracts nodes (services, stores, channels,
// externals) and typed interaction edges (call, read, write, publish, consume)
// with compiler-verified source file + line evidence straight from `.tasty`.
object Extract:

  final case class Anchor(file: String, line: Int, via: String)

  final case class NodeFact(
      id: String,
      kind: String,
      tech: String,
      file: String,
      line: Int
  )

  final case class EdgeFact(
      from: String,
      kind: String,
      to: String,
      evidence: Anchor
  )

  final case class Graph(
      nodes: SortedMap[String, NodeFact],
      edges: List[EdgeFact]
  )

  private val ServicePrefix = "shop.services."
  private val InfraPrefix = "shop.infra."
  private val ResourceOps = Set("read", "write", "publish", "consume", "call")

  def main(args: Array[String]): Unit =
    val classesDir = Paths.get(args.headOption.getOrElse(".out")).toAbsolutePath.normalize()
    val outFile = Paths.get(args.lift(1).getOrElse("wiremap.gen.cue")).toAbsolutePath.normalize()
    val rootDir = Paths.get(".").toAbsolutePath.normalize()

    if !Files.isDirectory(classesDir) then
      System.err.println(s"classes directory not found: $classesDir (compile src/ first)")
      sys.exit(1)

    val tastyFiles =
      Files
        .walk(classesDir)
        .toScala(List)
        .filter(p => Files.isRegularFile(p) && p.toString.endsWith(".tasty"))
        .map(_.toString)
        .sorted

    if tastyFiles.isEmpty then
      System.err.println(s"no .tasty files found under $classesDir")
      sys.exit(1)

    val inspector = new WiremapInspector(rootDir)
    val ok = TastyInspector.inspectAllTastyFiles(tastyFiles, Nil, List(classesDir.toString))(inspector)
    if !ok then
      System.err.println("TASTy inspection reported errors")
      sys.exit(1)

    val cue = renderCue(inspector.graph())
    Files.writeString(outFile, cue)
    println(s"wrote $outFile (${tastyFiles.size} tasty files)")

  private def kebab(name: String): String =
    name
      .replaceAll("([a-z0-9])([A-Z])", "$1-$2")
      .toLowerCase

  private def relPath(root: Path, raw: String): String =
    val p = Paths.get(raw)
    if p.isAbsolute then root.relativize(p.normalize()).toString.replace('\\', '/')
    else raw.replace('\\', '/')

  private final class WiremapInspector(rootDir: Path) extends Inspector:
    private val nodesBuf = mutable.Map.empty[String, NodeFact]
    private val edgesBuf = mutable.ListBuffer.empty[EdgeFact]

    def graph(): Graph =
      val deduped = edgesBuf
        .distinctBy(e => (e.from, e.kind, e.to, e.evidence.file, e.evidence.line))
        .sortBy(e => (e.from, e.kind, e.to, e.evidence.file, e.evidence.line))
        .toList
      Graph(SortedMap.from(nodesBuf), deduped)

    def inspect(using Quotes)(tastys: List[Tasty[quotes.type]]): Unit =
      import quotes.reflect.*

      def cleanName(sym: Symbol): String = sym.fullName.stripSuffix("$")

      def nodeKind(sym: Symbol): Option[String] =
        val full = cleanName(sym)
        if full.startsWith(ServicePrefix) && !sym.flags.is(Flags.Trait) && !sym.flags.is(Flags.Module) then
          Some("service")
        else if full.startsWith(InfraPrefix) && !sym.flags.is(Flags.Trait) && !sym.flags.is(Flags.Module) then
          val parents = sym.typeRef.baseClasses.map(_.name)
          if parents.contains("Store") then Some("store")
          else if parents.contains("Channel") then Some("channel")
          else if parents.contains("External") then Some("external")
          else None
        else None

      for tasty <- tastys do
        object Collector extends TreeTraverser:
          override def traverseTree(tree: Tree)(owner: Symbol): Unit =
            tree match
              case cd: ClassDef =>
                val sym = cd.symbol
                nodeKind(sym).foreach { kind =>
                  val id = kebab(sym.name)
                  val file = relPath(rootDir, cd.pos.sourceFile.path)
                  val line = cd.pos.startLine + 1
                  nodesBuf(id) = NodeFact(id, kind, "scala", file, line)

                  if kind == "service" then
                    // Walk method bodies to extract typed interaction edges + source anchors.
                    cd.body.foreach {
                      case dd: DefDef if !dd.symbol.isClassConstructor && !dd.symbol.flags.is(Flags.Synthetic) =>
                        object BodyWalker extends TreeTraverser:
                          override def traverseTree(t: Tree)(o: Symbol): Unit =
                            t match
                              case Select(qual, member) =>
                                val targetSym = qual.tpe.dealias.typeSymbol
                                val targetFull = cleanName(targetSym)
                                val targetId = kebab(targetSym.name)
                                val anchor = Anchor(
                                  file = relPath(rootDir, t.pos.sourceFile.path),
                                  line = t.pos.startLine + 1,
                                  via = s"${sym.name}.${dd.name} -> ${targetSym.name}.$member"
                                )
                                if targetFull.startsWith(InfraPrefix) && ResourceOps.contains(member) then
                                  edgesBuf += EdgeFact(id, member, targetId, anchor)
                                else if targetFull.startsWith(ServicePrefix) && targetId != id && !member.contains("$") then
                                  edgesBuf += EdgeFact(id, "call", targetId, anchor)
                              case _ => ()
                            traverseTreeChildren(t)(o)
                        BodyWalker.traverseTree(dd)(dd.symbol)
                      case _ => ()
                    }
                }
              case _ => ()
            traverseTreeChildren(tree)(owner)

        Collector.traverseTree(tasty.ast)(Symbol.noSymbol)

  private def q(s: String): String =
    "\"" + s.replace("\\", "\\\\").replace("\"", "\\\"") + "\""

  private def renderCue(g: Graph): String =
    val sb = new StringBuilder
    sb.append("// Code generated by tools/extract.scala from compiled Scala 3 .tasty files. DO NOT EDIT.\n")
    sb.append("package wiremap\n\n")
    sb.append("observation: {\n")

    sb.append("\tnodes: {\n")
    for (_, n) <- g.nodes do
      sb.append(s"\t\t${q(n.id)}: {\n")
      sb.append(s"\t\t\tkind: ${q(n.kind)}\n")
      sb.append(s"\t\t\ttech: ${q(n.tech)}\n")
      sb.append(s"\t\t\tevidence: {file: ${q(n.file)}, line: ${n.line}}\n")
      sb.append("\t\t}\n")
    sb.append("\t}\n")

    sb.append("\tedges: [\n")
    for e <- g.edges do
      sb.append("\t\t{\n")
      sb.append(s"\t\t\tfrom: ${q(e.from)}\n")
      sb.append(s"\t\t\tkind: ${q(e.kind)}\n")
      sb.append(s"\t\t\tto:   ${q(e.to)}\n")
      sb.append(s"\t\t\tevidence: {file: ${q(e.evidence.file)}, line: ${e.evidence.line}, via: ${q(e.evidence.via)}}\n")
      sb.append("\t\t},\n")
    sb.append("\t]\n")

    sb.append("}\n")
    sb.toString
