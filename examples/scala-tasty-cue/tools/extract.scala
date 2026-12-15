//> using scala 3.8.3
//> using dep org.scala-lang::scala3-tasty-inspector:3.8.3

import java.nio.file.{Files, Path, Paths}
import scala.collection.immutable.{SortedMap, SortedSet}
import scala.collection.mutable
import scala.jdk.StreamConverters.*
import scala.quoted.*
import scala.tasty.inspector.*

// Deterministic TASTy adapter: inspects compiled Scala 3 `.tasty` files and
// emits a CUE observation of domain records/ADTs, public method signatures,
// and typed cross-class references found inside class and method bodies.
object Extract:

  final case class RecordFact(
      kind: String,
      fields: SortedMap[String, String],
      cases: List[String]
  )

  final case class MethodFact(
      parameters: SortedMap[String, String],
      returnType: String
  )

  final case class Facts(
      records: SortedMap[String, RecordFact],
      methods: SortedMap[String, SortedMap[String, MethodFact]],
      references: SortedMap[String, List[String]]
  )

  private val RootPrefix = "order."

  def main(args: Array[String]): Unit =
    val classesDir = Paths.get(args.headOption.getOrElse(".out")).toAbsolutePath.normalize()
    val outFile = Paths.get(args.lift(1).getOrElse("extract.gen.cue")).toAbsolutePath.normalize()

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

    val inspector = new StructureInspector
    val ok = TastyInspector.inspectAllTastyFiles(tastyFiles, Nil, List(classesDir.toString))(inspector)
    if !ok then
      System.err.println("TASTy inspection reported errors")
      sys.exit(1)

    val cue = renderCue(inspector.facts())
    Files.writeString(outFile, cue)
    println(s"wrote $outFile (${tastyFiles.size} tasty files)")

  private final class StructureInspector extends Inspector:
    private val recordsBuf = mutable.Map.empty[String, RecordFact]
    private val methodsBuf = mutable.Map.empty[String, mutable.Map[String, MethodFact]]
    private val refsBuf = mutable.Map.empty[String, mutable.Set[String]]

    def facts(): Facts =
      Facts(
        records = SortedMap.from(recordsBuf),
        methods = SortedMap.from(methodsBuf.view.mapValues(m => SortedMap.from(m))),
        references = SortedMap.from(refsBuf.view.mapValues(_.toList.sorted))
      )

    def inspect(using Quotes)(tastys: List[Tasty[quotes.type]]): Unit =
      import quotes.reflect.*

      def cleanName(sym: Symbol): String =
        sym.fullName.stripSuffix("$")

      def shortType(tpe: TypeRepr): String =
        tpe.dealias match
          case AppliedType(tycon, args) =>
            s"${tycon.typeSymbol.name}[${args.map(shortType).mkString(", ")}]"
          case other =>
            other.typeSymbol.name

      def ownerClass(sym: Symbol): Option[String] =
        var cur = sym
        while !cur.isNoSymbol && !cur.isPackageDef do
          val name = cleanName(cur)
          if cur.isClassDef && name.startsWith(RootPrefix) && !cur.flags.is(Flags.Module) && !cur.flags.is(Flags.Synthetic) then
            return Some(name)
          cur = cur.owner
        None

      def collectRefs(selfName: String, tree: Tree): Set[String] =
        val found = mutable.Set.empty[String]
        def recordSym(sym: Symbol): Unit =
          if !sym.isNoSymbol then
            val full = cleanName(sym)
            if full.startsWith(RootPrefix) && sym.isClassDef && !sym.flags.is(Flags.Module) && !sym.flags.is(Flags.Synthetic) then
              if full != selfName then found += full
            else
              ownerClass(sym).filter(_ != selfName).foreach(found += _)

        object Walker extends TreeTraverser:
          override def traverseTree(t: Tree)(owner: Symbol): Unit =
            t match
              case tt: TypeTree =>
                recordSym(tt.tpe.dealias.typeSymbol)
                tt.tpe.dealias match
                  case AppliedType(tycon, args) =>
                    recordSym(tycon.typeSymbol)
                    args.foreach(a => recordSym(a.dealias.typeSymbol))
                  case _ => ()
              case r: Ref =>
                recordSym(r.symbol)
              case _ => ()
            traverseTreeChildren(t)(owner)

        Walker.traverseTree(tree)(Symbol.noSymbol)
        found.toSet

      for tasty <- tastys do
        object Collector extends TreeTraverser:
          override def traverseTree(tree: Tree)(owner: Symbol): Unit =
            tree match
              case cd: ClassDef =>
                val sym = cd.symbol
                val full = cleanName(sym)
                if full.startsWith(RootPrefix) && !sym.flags.is(Flags.Module) && !sym.flags.is(Flags.Synthetic) then
                  // 1. Domain records (case classes & enums)
                  if sym.flags.is(Flags.Enum) then
                    val cases = sym.children.map(_.name).sorted
                    recordsBuf(full) = RecordFact("enum", SortedMap.empty, cases)
                  else if sym.flags.is(Flags.Case) then
                    val fields = SortedMap.from(
                      sym.caseFields.map(f => f.name -> shortType(f.tree.asInstanceOf[ValDef].tpt.tpe))
                    )
                    recordsBuf(full) = RecordFact("case_class", fields, Nil)

                  // 2. Public declared methods on non-record classes
                  if !sym.flags.is(Flags.Enum) && !sym.flags.is(Flags.Case) then
                    val classMethods = methodsBuf.getOrElseUpdate(full, mutable.Map.empty)
                    cd.body.foreach {
                      case dd: DefDef
                          if !dd.symbol.isClassConstructor
                            && !dd.symbol.flags.is(Flags.Synthetic)
                            && !dd.symbol.flags.is(Flags.Private)
                            && !dd.symbol.flags.is(Flags.Protected) =>
                        val params = SortedMap.from(
                          dd.termParamss.flatMap(_.params).map(p => p.name -> shortType(p.tpt.tpe))
                        )
                        classMethods(dd.name) = MethodFact(params, shortType(dd.returnTpt.tpe))
                      case _ => ()
                    }

                  // 3. Typed cross-class references in the class AST (params, types, method bodies)
                  val refs = refsBuf.getOrElseUpdate(full, mutable.Set.empty)
                  refs ++= collectRefs(full, cd)
              case _ => ()
            traverseTreeChildren(tree)(owner)

        Collector.traverseTree(tasty.ast)(Symbol.noSymbol)

  private def q(s: String): String =
    "\"" + s.replace("\\", "\\\\").replace("\"", "\\\"") + "\""

  private def renderCue(f: Facts): String =
    val sb = new StringBuilder
    sb.append("// Code generated by tools/extract.scala from compiled Scala 3 .tasty files. DO NOT EDIT.\n")
    sb.append("package envelope\n\n")
    sb.append("observation: {\n")

    sb.append("\trecords: {\n")
    for (name, rec) <- f.records do
      sb.append(s"\t\t${q(name)}: {\n")
      sb.append(s"\t\t\tkind: ${q(rec.kind)}\n")
      if rec.fields.nonEmpty then
        sb.append("\t\t\tfields: {\n")
        for (fname, ftype) <- rec.fields do
          sb.append(s"\t\t\t\t$fname: ${q(ftype)}\n")
        sb.append("\t\t\t}\n")
      if rec.cases.nonEmpty then
        sb.append(s"\t\t\tcases: [${rec.cases.map(q).mkString(", ")}]\n")
      sb.append("\t\t}\n")
    sb.append("\t}\n")

    sb.append("\tmethods: {\n")
    for (cls, ms) <- f.methods do
      sb.append(s"\t\t${q(cls)}: {\n")
      for (mname, m) <- ms do
        sb.append(s"\t\t\t$mname: {\n")
        sb.append("\t\t\t\tparameters: {")
        if m.parameters.nonEmpty then
          sb.append(m.parameters.map((k, v) => s"$k: ${q(v)}").mkString(", "))
        sb.append("}\n")
        sb.append(s"\t\t\t\treturn: ${q(m.returnType)}\n")
        sb.append("\t\t\t}\n")
      sb.append("\t\t}\n")
    sb.append("\t}\n")

    sb.append("\treferences: {\n")
    for (cls, refs) <- f.references do
      sb.append(s"\t\t${q(cls)}: {\n")
      sb.append(s"\t\t\ttargets: [${refs.map(q).mkString(", ")}]\n")
      sb.append("\t\t}\n")
    sb.append("\t}\n")

    sb.append("}\n")
    sb.toString
