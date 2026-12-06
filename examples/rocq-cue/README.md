# Rocq + CUE layered verification example

A minimal executable example of the pipeline in [`docs/rocq.md`](../../docs/rocq.md):

- [`Clamp.v`](Clamp.v) defines a `clamp` function, proves two behavioral properties (`clamp_in_bounds`, `clamp_idempotent`) and `policy_valid`, and exports concrete retry bounds (`min_retries`, `max_retries`).
- [`observe.sh`](observe.sh) compiles `Clamp.v` with the Rocq kernel, queries `Print Assumptions` and the policy constants, and emits `observation.gen.cue`.
- [`envelope.cue`](envelope.cue) unifies the observation with human-owned structural bounds (`1 <= min_retries <= max_retries <= 10`) and requires every listed theorem to have `axioms: []`.

## Run

```sh
cd examples/rocq-cue
sh observe.sh
cue vet -c .
```

## Two failure modes

1. **Axiom leak:** replace `Qed.` with `Admitted.` on `clamp_in_bounds` in `Clamp.v`, then re-run `sh observe.sh && cue vet -c .`. Rocq still compiles the file, but `Print Assumptions` surfaces the axiom and `cue vet` rejects `conforms.proofs.clamp_in_bounds.axioms`.
2. **Structural bound violation:** set `max_retries := 20` in `Clamp.v` and re-run. `policy_valid` still holds in Rocq (`1 <= 20`), but `cue vet` rejects `conforms.policy.max_retries` against `<=10`.
