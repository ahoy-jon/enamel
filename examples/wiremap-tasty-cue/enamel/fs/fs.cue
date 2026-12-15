package fs

// Filesystem membrane enforcing the shop sources, TASTy extractor, and rules.
mustExist: [
	"src/infra/Topology.scala",
	"src/services/Billing.scala",
	"src/services/Checkout.scala",
	"src/services/Storefront.scala",
	"groups.cue",
	"rules.cue",
	"tools/extract.scala",
]

mustNotExist: [
	".env",
]

globsMatch: [
	"src/**/*.scala",
]

closedDirs: {
	"src/services": {
		ext: ".scala"
		declared: ["Billing.scala", "Checkout.scala", "Storefront.scala"]
	}
}
