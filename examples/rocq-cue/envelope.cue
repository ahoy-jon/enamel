// Human-owned intent: structural policy bounds + required axiom-free Rocq proofs.
package rocqcue

#ProofEvidence: {
	checked: true
	axioms:  []
}

#Intent: {
	module: "Clamp"
	proofs: {
		clamp_in_bounds:  #ProofEvidence
		clamp_idempotent: #ProofEvidence
		policy_valid:     #ProofEvidence
	}
	policy: {
		min_retries: int & >=1
		max_retries: int & <=10 & >=min_retries
	}
}

conforms: #Intent & observation
