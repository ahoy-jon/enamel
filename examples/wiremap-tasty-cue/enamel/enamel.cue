generators: {
	wiremap_tasty: {
		description: "Compile Scala 3 shop services and project Wiremap-style nodes, edges, and file:line evidence from .tasty"
		run:         "cd .. && scala-cli compile -d .out src && scala-cli run tools/extract.scala -- .out wiremap.gen.cue && cue fmt wiremap.gen.cue"
	}
}
