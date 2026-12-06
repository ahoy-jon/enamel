package fs

// Filesystem membrane enforcing the structural evidence declared in service.cue.
mustExist: [
	"tests/subscription-service.test.ts",
	"tests/integration/postgres-invariants.test.ts",
	"migrations/001_initial.sql",
	"src/workers/outbox.ts",
	"openapi.yaml",
	"enamel/program-schema.gen.cue",
]

mustNotExist: [
	".env",
]

globsMatch: [
	"migrations/*.sql",
	"src/**/*.ts",
	"enamel/*.cue",
]

closedDirs: {
	migrations: {
		ext: ".sql"
		declared: ["001_initial.sql"]
	}
	enamel: {
		ext: ".cue"
		declared: [
			"architecture.cue",
			"program-schema.gen.cue",
			"schema.cue",
			"service.cue",
		]
	}
}
