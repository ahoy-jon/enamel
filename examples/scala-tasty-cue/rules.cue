package envelope

// Stable shapes promised by tools/extract.scala. Closed definitions reject
// malformed generated observations as well as contract disagreements.
#Parameter: {
	[string]: string
}

#Record: {
	kind: "case_class" | "enum"
	fields?: [string]: string
	cases?: [...string]
}

#Method: {
	parameters: #Parameter
	return:     string
}

#ClassReferences: {
	targets: [...string]
}

#Observation: {
	records: [string]: #Record
	methods: [string]: [string]: #Method
	references: [string]: #ClassReferences
}

// Turn the architectural policy into closed, per-class reference constraints.
#ReferencesFollowArchitecture: {
	for cls, allowed in architecture.allowedReferences {
		"\(cls)": {
			targets: allowed
		}
	}
}

observation: #Observation

// Unification requires every intended record and method to match what the
// Scala 3 compiler emitted into .tasty, and every class to respect the
// layered dependency policy.
conforms: intent & observation & {
	references: close(#ReferencesFollowArchitecture)
}
