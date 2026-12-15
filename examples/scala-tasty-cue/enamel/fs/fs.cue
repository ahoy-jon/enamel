package fs

// Filesystem membrane enforcing the Scala sources and envelope files referenced
// by architecture.cue, rules.cue, and spec.cue.
mustExist: [
	"src/domain/Order.scala",
	"src/data/OrderRepository.scala",
	"src/service/OrderService.scala",
	"src/api/OrderEndpoint.scala",
	"architecture.cue",
	"rules.cue",
	"spec.cue",
	"tools/extract.scala",
]

mustNotExist: [
	".env",
]

globsMatch: [
	"src/**/*.scala",
]

closedDirs: {
	"src/domain": {
		ext: ".scala"
		declared: ["Order.scala"]
	}
	"src/api": {
		ext: ".scala"
		declared: ["OrderEndpoint.scala"]
	}
}
