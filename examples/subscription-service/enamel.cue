generators: {
	programSchema: {
		description: "Extract program database contract into enamel/program-schema.gen.cue"
		run:         "node tools/extract-program-schema.mjs"
	}
}
