generators: {
	typescript: {
		description: "Observe TypeScript functions and imports via typescript-language-server"
		run:         "cd .. && deno task extract && cue fmt extract.gen.cue"
	}
}
