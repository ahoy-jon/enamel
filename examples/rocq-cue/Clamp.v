(* Minimal behavioral model verified by the Rocq kernel. *)
From Stdlib Require Import Arith Lia.

Definition clamp (lo hi x : nat) : nat :=
  Nat.min hi (Nat.max lo x).

Theorem clamp_in_bounds :
  forall lo hi x, lo <= hi -> lo <= clamp lo hi x /\ clamp lo hi x <= hi.
Proof.
  intros lo hi x Hle. unfold clamp. lia.
Qed.

Theorem clamp_idempotent :
  forall lo hi x, lo <= hi -> clamp lo hi (clamp lo hi x) = clamp lo hi x.
Proof.
  intros lo hi x Hle. unfold clamp. lia.
Qed.

Definition min_retries : nat := 1.
Definition max_retries : nat := 5.

Theorem policy_valid : min_retries <= max_retries.
Proof.
  unfold min_retries, max_retries. lia.
Qed.
