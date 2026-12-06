(* ===================================================================== *)
(*  Limits of the model in TripleAdjonction.v                            *)
(*                                                                       *)
(*  Each limit listed in ../LIMITS.md is stated and checked here, so     *)
(*  the summary is backed by proofs and not only by prose.               *)
(*                                                                       *)
(*   L1. The TripleAdj record can be inhabited, but nothing in           *)
(*       TripleAdjonction.v builds an instance tied to CUE.              *)
(*   L2. TripleAdjonction.v accepts a system by *subsumption*:           *)
(*       U(s) & c = U(s). Enamel's `cue vet` accepts it by               *)
(*       *compatibility*: U(s) & c is not bottom. Under compatibility,   *)
(*       gamma(c1 & c2) = gamma(c1) /\ gamma(c2) is false as soon as an   *)
(*       observation is partial (counterexample below).                  *)
(*   L3. The law comes back when the observation is concrete (an atom    *)
(*       of the lattice) on the constrained paths: then compatibility    *)
(*       and subsumption are the same check (general theorems below,     *)
(*       lifted to multi-constraint unification and branching search).   *)
(*   L4. Any left adjoint F ⊣ U yields a least model, so Section 3's     *)
(*       disjunction counterexample formally rules out F ⊣ U.            *)
(*   L5. For a Horn theory P (Section 2), free model generation F_P is   *)
(*       left adjoint to the forgetful functor U_P : Mod(P) -> Interp,   *)
(*       and F_P(∅) is the least model.                                  *)
(*   L6. With joins (sup) in the constraint lattice, alpha ⊣ gamma_c is  *)
(*       a genuine Galois connection and gamma_meet follows directly     *)
(*       from right_adjoint_preserves_meets (Section 1).                 *)
(* ===================================================================== *)

From Stdlib Require Import List Permutation Bool.
From Enamel Require Import TripleAdjonction.
Import ListNotations.

(* ===================================================================== *)
(** * L1. TripleAdj is satisfiable (identity on Prop)                     *)
(* ===================================================================== *)

Definition PropPO : PO :=
  {| carrier := Prop;
     leq := fun a b => a -> b;
     leq_refl := fun _ x => x;
     leq_trans := fun _ _ _ f g x => g (f x) |}.

(** So the corollaries of section 1 are not vacuous. They are still not
    connected to section 4: there, [gamma_c] goes to [Sys -> Prop], not
    to [Sys], and [gamma_meet] is proved directly. *)
Definition identity_triple : TripleAdj PropPO PropPO.
Proof.
  refine {| F := fun x => x; U := fun x => x; gamma := fun x => x |};
    intros a b; simpl; tauto.
Defined.

(* ===================================================================== *)
(** * L3. General theorem: compatibility with concrete observations      *)
(* ===================================================================== *)

Section Compatibility.
  (** Same lattice hypotheses as section 4 of TripleAdjonction.v, plus a
      bottom element (`_|_`, a CUE conflict). *)
  Variable Cstr : Type.
  Variable meet : Cstr -> Cstr -> Cstr.
  Variable top bot : Cstr.
  Hypothesis meet_assoc : forall x y z, meet x (meet y z) = meet (meet x y) z.
  Hypothesis meet_comm  : forall x y, meet x y = meet y x.
  Hypothesis meet_idem  : forall x, meet x x = x.
  Hypothesis meet_top   : forall x, meet top x = x.
  Hypothesis meet_bot   : forall x, meet bot x = bot.

  Variable Sys : Type.
  Variable U_obs : Sys -> Cstr.

  (** What `cue vet` checks: unification does not conflict. *)
  Definition compatible (c : Cstr) (s : Sys) : Prop := meet (U_obs s) c <> bot.

  (** One direction always holds: if the joint check passes, every
      separate check passes. *)
  Theorem compatible_meet_split :
    forall c1 c2 s, compatible (meet c1 c2) s -> compatible c1 s /\ compatible c2 s.
  Proof.
    unfold compatible. intros c1 c2 s H. split; intro E; apply H.
    - rewrite meet_assoc, E. apply meet_bot.
    - rewrite (meet_comm c1 c2), meet_assoc, E. apply meet_bot.
  Qed.

  (** A concrete observation is an atom: not bottom, and any constraint
      either accepts it unchanged or conflicts with it. In CUE terms: the
      observation is fully concrete on every path a constraint mentions. *)
  Definition concrete (o : Cstr) : Prop :=
    o <> bot /\ forall c, meet o c = o \/ meet o c = bot.

  (** For a concrete observation, compatibility is subsumption. *)
  Theorem compatible_iff_subsumed :
    forall s c, concrete (U_obs s) ->
      compatible c s <-> cle Cstr meet (U_obs s) c.
  Proof.
    unfold compatible, cle. intros s c [Hnb Hat]. split.
    - intro H. destruct (Hat c) as [E|E]; [exact E | contradiction].
    - intros E. rewrite E. exact Hnb.
  Qed.

  (** So the validation law of docs/adjunctions.md holds under
      compatibility, but only for concrete observations. *)
  Theorem compatible_meet_concrete :
    forall c1 c2 s, concrete (U_obs s) ->
      compatible (meet c1 c2) s <-> compatible c1 s /\ compatible c2 s.
  Proof.
    intros c1 c2 s Hc. split; [apply compatible_meet_split|].
    intros [H1 H2].
    apply compatible_iff_subsumed in H1, H2; try exact Hc.
    unfold compatible, cle in *. rewrite meet_assoc, H1, H2.
    exact (proj1 Hc).
  Qed.

  Theorem compatible_top_concrete :
    forall s, concrete (U_obs s) -> compatible top s.
  Proof.
    intros s [Hnb _]. unfold compatible.
    rewrite meet_comm, meet_top. exact Hnb.
  Qed.

  (** Multi-constraint composition under compatibility (concrete observations). *)
  Theorem compatible_unify_concrete :
    forall l s, concrete (U_obs s) ->
      compatible (unify Cstr meet top l) s <->
      Forall (fun c => compatible c s) l.
  Proof.
    induction l as [|c rest IH]; intros s Hc; simpl.
    - split; [constructor | intros _; now apply compatible_top_concrete].
    - rewrite compatible_meet_concrete by exact Hc.
      rewrite IH by exact Hc.
      split.
      + intros [H1 H2]. now constructor.
      + intro H. inversion H; subst. now split.
  Qed.

  Hypothesis compat_dec : forall c s, {compatible c s} + {~ compatible c s}.

  Definition check_compat (c : Cstr) (s : Sys) : bool :=
    if compat_dec c s then true else false.

  Lemma check_compat_correct :
    forall c s, check_compat c s = true <-> compatible c s.
  Proof.
    intros c s. unfold check_compat.
    destruct (compat_dec c s); split; intro H; congruence || contradiction.
  Qed.

  (** Branching / checkpointed search tree (multi-shot exploration). *)
  Inductive SearchTree : Type :=
  | Propose : Sys -> SearchTree
  | Branch  : list SearchTree -> SearchTree.

  Fixpoint search_tree (check : Sys -> bool) (t : SearchTree) : option Sys :=
    match t with
    | Propose s => if check s then Some s else None
    | Branch ts =>
        (fix go (l : list SearchTree) : option Sys :=
           match l with
           | [] => None
           | t' :: rest =>
               match search_tree check t' with
               | Some s => Some s
               | None => go rest
               end
           end) ts
    end.

  Lemma search_tree_sound :
    forall (check : Sys -> bool) (t : SearchTree) (s : Sys),
      search_tree check t = Some s -> check s = true.
  Proof.
    intros check.
    fix IH 1. intros [s0 | ts] s H; simpl in H.
    - destruct (check s0) eqn:E; [injection H as <-; exact E | discriminate].
    - induction ts as [|t' rest IHts]; simpl in H; [discriminate|].
      destruct (search_tree check t') as [s0|] eqn:Et.
      + injection H as <-. exact (IH t' s0 Et).
      + exact (IHts H).
  Qed.

  (** Soundness of branching / multi-shot exploration under `cue vet`
      (`compatible`) when the accepted candidate's observation is concrete. *)
  Theorem branch_search_sound :
    forall t l l' s,
      Permutation l l' ->
      search_tree (check_compat (unify Cstr meet top l)) t = Some s ->
      concrete (U_obs s) ->
      compatible (unify Cstr meet top l') s /\
      Forall (fun c => compatible c s) l'.
  Proof.
    intros t l l' s Hp Hsearch Hc.
    apply search_tree_sound in Hsearch.
    apply check_compat_correct in Hsearch.
    rewrite (unify_perm Cstr meet top meet_assoc meet_comm _ _ Hp) in Hsearch.
    split; [exact Hsearch | now apply compatible_unify_concrete].
  Qed.
End Compatibility.

(* ===================================================================== *)
(** * L2. Counterexample: a partial observation                          *)
(* ===================================================================== *)

(** One CUE field: `_` (top), a literal, or `_|_` (bottom). *)
Inductive Field := Top | Lit (n : nat) | Bot.

Definition fmeet (x y : Field) : Field :=
  match x, y with
  | Top, z | z, Top => z
  | Bot, _ | _, Bot => Bot
  | Lit a, Lit b => if Nat.eqb a b then Lit a else Bot
  end.

(** It satisfies every lattice hypothesis used above, so it is a
    legitimate instance of both TripleAdjonction.v section 4 and
    [Compatibility]. *)
Lemma fmeet_comm : forall x y, fmeet x y = fmeet y x.
Proof.
  intros [| a |] [| b |]; simpl; try reflexivity.
  rewrite PeanoNat.Nat.eqb_sym.
  destruct (Nat.eqb b a) eqn:E; [apply PeanoNat.Nat.eqb_eq in E; subst|]; reflexivity.
Qed.

Lemma fmeet_idem : forall x, fmeet x x = x.
Proof. intros [| a |]; simpl; try reflexivity. now rewrite PeanoNat.Nat.eqb_refl. Qed.

Lemma fmeet_top : forall x, fmeet Top x = x.
Proof. reflexivity. Qed.

Lemma fmeet_bot : forall x, fmeet Bot x = Bot.
Proof. intros [| a |]; reflexivity. Qed.

Lemma fmeet_assoc : forall x y z, fmeet x (fmeet y z) = fmeet (fmeet x y) z.
Proof.
  intros [| a |] [| b |] [| c |]; simpl; try reflexivity;
    repeat (match goal with |- context [Nat.eqb ?p ?q] =>
              destruct (Nat.eqb p q) eqn:? end; simpl; try reflexivity);
    repeat match goal with H : Nat.eqb _ _ = _ |- _ =>
      first [apply PeanoNat.Nat.eqb_eq in H | apply PeanoNat.Nat.eqb_neq in H] end;
    subst; try congruence; rewrite PeanoNat.Nat.eqb_refl in *; congruence.
Qed.

(** The system's field was not observed (translucency): U(s) = `_`.
    Team 1 requires `x: 1`, team 2 requires `x: 2`. *)
Definition unobserved (_ : Datatypes.unit) : Field := Top.

(** Each separate `cue vet` passes, the joint one fails: the law
    gamma(c1 & c2) = gamma(c1) /\ gamma(c2) is false under compatibility. *)
Theorem compatibility_breaks_meet_law :
  compatible Field fmeet Bot Datatypes.unit unobserved (Lit 1) tt /\
  compatible Field fmeet Bot Datatypes.unit unobserved (Lit 2) tt /\
  ~ compatible Field fmeet Bot Datatypes.unit unobserved (fmeet (Lit 1) (Lit 2)) tt.
Proof. unfold compatible, unobserved; simpl; repeat split; congruence. Qed.

(** The same observation is rejected by both teams under the subsumption
    check of TripleAdjonction.v: that model is sound, but it is not the
    check Enamel runs. *)
Theorem subsumption_rejects_unobserved :
  ~ cle Field fmeet (unobserved tt) (Lit 1) /\
  ~ cle Field fmeet (unobserved tt) (Lit 2).
Proof. unfold cle, unobserved; simpl; split; congruence. Qed.

(** And the observation is not concrete, as L3 requires. *)
Theorem unobserved_not_concrete : ~ concrete Field fmeet Bot (unobserved tt).
Proof.
  unfold concrete, unobserved. intros [_ H].
  destruct (H (Lit 1)) as [E|E]; simpl in E; discriminate.
Qed.

(* ===================================================================== *)
(** * L4. Connecting adjunctions (Section 1) to disjunction (Section 3)  *)
(* ===================================================================== *)

(** Any left adjoint F ⊣ U maps each specification c to a least model of c
    among systems satisfying c ⊑ U s. *)
Theorem left_adjoint_yields_least_model :
  forall {C S : PO} (F : C -> S) (U : S -> C),
    adjoint F U ->
    forall c, c ⊑ U (F c) /\ forall s, c ⊑ U s -> F c ⊑ s.
Proof.
  intros C S F U Hadj c. split.
  - apply (TripleAdjonction.unit F U Hadj).
  - intros s Hs. apply Hadj. exact Hs.
Qed.

Definition Atom2InterpPO : PO :=
  {| carrier := atom2 -> Prop;
     leq := fun M N => forall x, M x -> N x;
     leq_refl := fun _ _ H => H;
     leq_trans := fun _ _ _ H1 H2 x Hx => H2 x (H1 x Hx) |}.

(** Therefore, any specification preorder containing a disjunctive
    constraint [c_or] whose satisfaction predicate is [dmodel] cannot
    admit a left adjoint F ⊣ U. *)
Theorem no_left_adjoint_for_disjunction :
  forall (C : PO) (c_or : C) (U : Atom2InterpPO -> C),
    (forall s, c_or ⊑ U s <-> dmodel s) ->
    ~ exists F : C -> Atom2InterpPO, adjoint F U.
Proof.
  intros C c_or U Hsat [F Hadj].
  destruct (left_adjoint_yields_least_model F U Hadj c_or) as [Hmod Hleast].
  apply no_initial_model.
  exists (F c_or). split.
  - apply Hsat. exact Hmod.
  - intros N HN. apply Hleast. apply Hsat. exact HN.
Qed.

Print Assumptions compatible_meet_concrete.
Print Assumptions compatible_unify_concrete.
Print Assumptions branch_search_sound.
Print Assumptions compatibility_breaks_meet_law.
Print Assumptions no_left_adjoint_for_disjunction.

(* ===================================================================== *)
(** * L5. Horn free-forgetful adjunction F ⊣ U (Section 2)               *)
(* ===================================================================== *)

Section HornAdjunction.
  Variable Atom : Type.
  Variable P : Theory Atom.

  Definition InterpPO : PO :=
    {| carrier := Interp Atom;
       leq := incl_I Atom;
       leq_refl := fun _ _ H => H;
       leq_trans := fun _ _ _ H1 H2 x Hx => H2 x (H1 x Hx) |}.

  Definition ModPO : PO :=
    {| carrier := { M : Interp Atom | model Atom P M };
       leq := fun M N => incl_I Atom (proj1_sig M) (proj1_sig N);
       leq_refl := fun _ _ H => H;
       leq_trans := fun _ _ _ H1 H2 x Hx => H2 x (H1 x Hx) |}.

  (** Forgetful functor U_P : Mod(P) -> Interp. *)
  Definition U_horn (M : ModPO) : InterpPO := proj1_sig M.

  (** Free P-model generated by an initial set of atoms X. *)
  Definition free_model_carrier (X : Interp Atom) : Interp Atom :=
    fun a => forall M, model Atom P M -> incl_I Atom X M -> M a.

  Lemma free_model_is_model :
    forall X, model Atom P (free_model_carrier X).
  Proof.
    intros X cl Hin Hbody M HM HX.
    apply (HM cl Hin). intros x Hx. exact (Hbody x Hx M HM HX).
  Qed.

  Definition F_horn (X : InterpPO) : ModPO :=
    exist _ (free_model_carrier X) (free_model_is_model X).

  (** F_horn ⊣ U_horn: free model generation is left adjoint to forgetting
      that an interpretation satisfies P. *)
  Theorem horn_free_forgetful_adjoint : @adjoint InterpPO ModPO F_horn U_horn.
  Proof.
    intros X [M HM]. simpl. unfold incl_I, free_model_carrier, U_horn; simpl.
    split.
    - intros H x Hx. apply H. intros N _ HXN. exact (HXN x Hx).
    - intros H x Hx. exact (Hx M HM H).
  Qed.

  (** On the empty set of generators, F_horn coincides with least_model. *)
  Theorem F_horn_empty_is_least_model :
    forall x,
      U_horn (F_horn (fun _ => False)) x <-> least_model Atom P x.
  Proof.
    intro x. unfold U_horn, F_horn, free_model_carrier, least_model; simpl.
    split; intros H M HM.
    - apply H; [exact HM | intros _ []].
    - intros _. exact (H M HM).
  Qed.
End HornAdjunction.

(* ===================================================================== *)
(** * L6. Galois connection α ⊣ γ with joins (connecting Sec. 1 and 4)   *)
(* ===================================================================== *)

Section GaloisWithJoins.
  Variable Cstr : Type.
  Variable meet : Cstr -> Cstr -> Cstr.
  Variable top  : Cstr.
  Hypothesis meet_assoc : forall x y z, meet x (meet y z) = meet (meet x y) z.
  Hypothesis meet_comm  : forall x y, meet x y = meet y x.
  Hypothesis meet_idem  : forall x, meet x x = x.
  Hypothesis meet_top   : forall x, meet top x = x.

  Let leq_c := cle Cstr meet.
  Let CPO_j := CPO Cstr meet meet_assoc meet_idem.

  (** Arbitrary joins (CUE disjunction `|` lifted to sets of observations). *)
  Variable sup : (Cstr -> Prop) -> Cstr.
  Hypothesis sup_ub  : forall (P : Cstr -> Prop) x, P x -> leq_c x (sup P).
  Hypothesis sup_lub : forall (P : Cstr -> Prop) c,
    (forall x, P x -> leq_c x c) -> leq_c (sup P) c.

  Variable Sys : Type.
  Variable U_obs : Sys -> Cstr.

  Definition SysSetPO : PO :=
    {| carrier := Sys -> Prop;
       leq := fun X Y => forall s, X s -> Y s;
       leq_refl := fun _ _ H => H;
       leq_trans := fun _ _ _ H1 H2 s Hs => H2 s (H1 s Hs) |}.

  (** Abstraction α(X) = ⊔ { U(s) | s ∈ X }. *)
  Definition alpha (X : SysSetPO) : CPO_j :=
    sup (fun o => exists s, X s /\ U_obs s = o).

  (** Concretization γ(c) = { s | U(s) ⊑ c }. *)
  Definition gamma_po (c : CPO_j) : SysSetPO :=
    gamma_c Cstr meet Sys U_obs c.

  (** Real Galois connection α ⊣ γ between sets of systems and CUE constraints. *)
  Theorem alpha_gamma_adjoint : @adjoint SysSetPO CPO_j alpha gamma_po.
  Proof.
    intros X c. unfold alpha, gamma_po, gamma_c; simpl. split.
    - intros H s Hs.
      eapply cle_trans; [exact meet_assoc | | exact H].
      apply sup_ub. exists s. split; [exact Hs | reflexivity].
    - intros H. apply sup_lub.
      intros o [s [Hs <-]]. exact (H s Hs).
  Qed.

  (** γ preserves meets as a direct corollary of Section 1's abstract
      theorem [right_adjoint_preserves_meets]. *)
  Theorem gamma_meet_from_adjunction :
    forall c1 c2,
      @is_meet SysSetPO (gamma_po c1) (gamma_po c2) (gamma_po (meet c1 c2)).
  Proof.
    intros c1 c2.
    apply (right_adjoint_preserves_meets alpha gamma_po alpha_gamma_adjoint).
    apply (meet_is_meet Cstr meet meet_assoc meet_comm meet_idem).
  Qed.

  (** Pointwise form γ(c1 & c2) = γ(c1) ∩ γ(c2) derived from [is_meet]. *)
  Corollary gamma_meet_pointwise :
    forall c1 c2 s,
      gamma_po (meet c1 c2) s <-> gamma_po c1 s /\ gamma_po c2 s.
  Proof.
    intros c1 c2 s.
    destruct (gamma_meet_from_adjunction c1 c2) as [H1 [H2 Hglb]].
    split.
    - intro Hs. split; [exact (H1 s Hs) | exact (H2 s Hs)].
    - intros [Hs1 Hs2].
      apply (Hglb (fun x => x = s)); [intros x ->; exact Hs1 | intros x ->; exact Hs2 | reflexivity].
  Qed.
End GaloisWithJoins.

Print Assumptions horn_free_forgetful_adjoint.
Print Assumptions F_horn_empty_is_least_model.
Print Assumptions alpha_gamma_adjoint.
Print Assumptions gamma_meet_from_adjunction.
Print Assumptions gamma_meet_pointwise.
