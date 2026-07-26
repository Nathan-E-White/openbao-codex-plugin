------------------------------ MODULE Activation ------------------------------
EXTENDS FiniteSets, TLC

\* A deliberately small protocol model. Crypto and filesystem behaviour belong to
\* integration tests; this model owns only the activation state transition.
Releases == {"r1", "r2", "untrusted"}
Trusted == {"r1", "r2"}

VARIABLES active, prior, candidate, verified, complete, failed,
          verifiedCandidates, completedCandidates
vars == <<active, prior, candidate, verified, complete, failed,
          verifiedCandidates, completedCandidates>>

Init == /\ active = "r1"
        /\ prior = "r1"
        /\ candidate = ""
        /\ verified = FALSE
        /\ complete = FALSE
        /\ failed = FALSE
        /\ verifiedCandidates = {"r1"}
        /\ completedCandidates = {"r1"}

Attempt(r) == /\ r \in Releases
              /\ candidate' = r
              /\ verified' = FALSE
              /\ complete' = FALSE
              /\ failed' = FALSE
              /\ UNCHANGED <<active, prior, verifiedCandidates, completedCandidates>>

Verify == /\ candidate \in Trusted
          /\ verified' = TRUE
          /\ verifiedCandidates' = verifiedCandidates \cup {candidate}
          /\ UNCHANGED <<active, prior, candidate, complete, failed, completedCandidates>>

Complete == /\ verified
            /\ complete' = TRUE
            /\ completedCandidates' = completedCandidates \cup {candidate}
            /\ UNCHANGED <<active, prior, candidate, verified, failed, verifiedCandidates>>

Activate == /\ complete
            /\ prior' = active
            /\ active' = candidate
            /\ UNCHANGED <<candidate, verified, complete, failed, verifiedCandidates, completedCandidates>>

Fail == /\ candidate # ""
        /\ prior' = active
        /\ candidate' = ""
        /\ verified' = FALSE
        /\ complete' = FALSE
        /\ failed' = TRUE
        /\ UNCHANGED <<active, verifiedCandidates, completedCandidates>>

Next == \E r \in Releases: Attempt(r) \/ Verify \/ Complete \/ Activate \/ Fail

TypeOK == /\ active \in Trusted
          /\ prior \in Trusted
          /\ candidate \in Releases \cup {""}
          /\ verified \in BOOLEAN
          /\ complete \in BOOLEAN
          /\ failed \in BOOLEAN
          /\ verifiedCandidates \subseteq Trusted
          /\ completedCandidates \subseteq Trusted

OnlyVerifiedCandidateBecomesActive == active \in verifiedCandidates \cap completedCandidates
FailedActivationPreservesPrior == failed => active = prior

Spec == Init /\ [][Next]_vars
=============================================================================
