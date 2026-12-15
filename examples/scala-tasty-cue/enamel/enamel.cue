generators: {
	scala_tasty: {
		description: "Compile Scala 3 sources and project .tasty AST symbols into extract.gen.cue"
		run:         "cd .. && scala-cli compile -d .out src && scala-cli run tools/extract.scala -- .out extract.gen.cue && cue fmt extract.gen.cue"
	}
}
