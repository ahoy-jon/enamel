package fs

// Filesystem membrane enforcing the modules referenced by architecture.cue and spec.cue.
mustExist: [
	"src/domain/user.ts",
	"src/infrastructure/database.ts",
	"src/data/userRepository.ts",
	"src/application/greetingService.ts",
	"src/presentation/greetingHandler.ts",
	"architecture.cue",
	"rules.cue",
	"spec.cue",
	"tools/extract.ts",
]

mustNotExist: [
	".env",
]

globsMatch: [
	"src/**/*.ts",
]

closedDirs: {
	"src/domain": {
		ext: ".ts"
		declared: ["user.ts"]
	}
	"src/presentation": {
		ext: ".ts"
		declared: ["greetingHandler.ts"]
	}
}
