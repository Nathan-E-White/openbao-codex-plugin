------------------------------ MODULE Activation ------------------------------
EXTENDS FiniteSets, TLC

\* This finite protocol model owns candidate admission and local selection order.
\* Crypto and filesystem durability remain integration-test concerns.
Callers == {"a", "b"}
Releases == {"r1", "r2", "untrusted"}
Trusted == {"r1", "r2"}

VARIABLES active, prior, candidate, verified, complete, failed, refused, lock,
          verifiedCandidates, completedCandidates
vars == <<active, prior, candidate, verified, complete, failed, refused, lock,
          verifiedCandidates, completedCandidates>>

Init == /\ active = "r1"
        /\ prior = "r1"
        /\ candidate = [c \in Callers |-> ""]
        /\ verified = [c \in Callers |-> FALSE]
        /\ complete = [c \in Callers |-> FALSE]
        /\ failed = [c \in Callers |-> FALSE]
        /\ refused = [c \in Callers |-> FALSE]
        /\ lock = ""
        /\ verifiedCandidates = {"r1"}
        /\ completedCandidates = {"r1"}

Attempt(c, r) == /\ c \in Callers /\ r \in Releases
                 /\ candidate' = [candidate EXCEPT ![c] = r]
                 /\ verified' = [verified EXCEPT ![c] = FALSE]
                 /\ complete' = [complete EXCEPT ![c] = FALSE]
                 /\ failed' = [failed EXCEPT ![c] = FALSE]
                 /\ refused' = [refused EXCEPT ![c] = FALSE]
                 /\ UNCHANGED <<active, prior, lock, verifiedCandidates, completedCandidates>>

Verify(c) == /\ candidate[c] \in Trusted
             /\ verified' = [verified EXCEPT ![c] = TRUE]
             /\ verifiedCandidates' = verifiedCandidates \cup {candidate[c]}
             /\ UNCHANGED <<active, prior, candidate, complete, failed, refused, lock, completedCandidates>>

Complete(c) == /\ verified[c]
               /\ complete' = [complete EXCEPT ![c] = TRUE]
               /\ completedCandidates' = completedCandidates \cup {candidate[c]}
               /\ UNCHANGED <<active, prior, candidate, verified, failed, refused, lock, verifiedCandidates>>

Acquire(c) == /\ lock = "" /\ complete[c]
              /\ lock' = c
              /\ prior' = active
              /\ UNCHANGED <<active, candidate, verified, complete, failed, refused, verifiedCandidates, completedCandidates>>

Activate(c) == /\ lock = c /\ complete[c]
               /\ active' = candidate[c]
               /\ lock' = ""
               /\ complete' = [complete EXCEPT ![c] = FALSE]
               /\ failed' = [x \in Callers |-> FALSE]
               /\ refused' = [x \in Callers |-> FALSE]
               /\ UNCHANGED <<prior, candidate, verified, verifiedCandidates, completedCandidates>>

Refuse(c) == /\ candidate[c] # ""
             /\ lock # "" /\ lock # c
             /\ candidate' = [candidate EXCEPT ![c] = ""]
             /\ verified' = [verified EXCEPT ![c] = FALSE]
             /\ complete' = [complete EXCEPT ![c] = FALSE]
             /\ refused' = [refused EXCEPT ![c] = TRUE]
             /\ UNCHANGED <<active, prior, lock, failed, verifiedCandidates, completedCandidates>>

Fail(c) == /\ candidate[c] # ""
           /\ candidate' = [candidate EXCEPT ![c] = ""]
           /\ verified' = [verified EXCEPT ![c] = FALSE]
           /\ complete' = [complete EXCEPT ![c] = FALSE]
           /\ failed' = [failed EXCEPT ![c] = TRUE]
           /\ prior' = active
           /\ UNCHANGED <<active, refused, lock, verifiedCandidates, completedCandidates>>

Next == \E c \in Callers:
          (\E r \in Releases: Attempt(c, r)) \/ Verify(c) \/ Complete(c) \/ Acquire(c) \/ Activate(c) \/ Refuse(c) \/ Fail(c)

TypeOK == /\ active \in Trusted
          /\ prior \in Trusted
          /\ candidate \in [Callers -> Releases \cup {""}]
          /\ verified \in [Callers -> BOOLEAN]
          /\ complete \in [Callers -> BOOLEAN]
          /\ failed \in [Callers -> BOOLEAN]
          /\ refused \in [Callers -> BOOLEAN]
          /\ lock \in Callers \cup {""}
          /\ verifiedCandidates \subseteq Trusted
          /\ completedCandidates \subseteq Trusted

OnlyVerifiedCandidateBecomesActive == active \in verifiedCandidates \cap completedCandidates
FailedActivationPreservesPrior == \A c \in Callers: failed[c] => active = prior
RefusedActivationPreservesPrior == \A c \in Callers: refused[c] => active = prior

Spec == Init /\ [][Next]_vars
=============================================================================
