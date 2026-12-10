# Name limits in verification refusals

Slug: refusals-name-their-limit
Model: not applicable — identifying a refusal's limit changes diagnostic output, not meaningful state
Acceptance:
- .kogen/intents/refusals-name-their-limit/acceptance.feature
- features/steps/refusals-name-their-limit__steps.js
- features/steps/refusals-name-their-limit__observer.js
- features/steps/refusals-name-their-limit__driver/main.go

Every refusal in kogen-verification caused by a limit identifies that limit and states its value. The refusal must name the specific limit and its configured value; refusals that omit either, including generic refusals without the limiting value, are rejected. This refile follows f6240771, whose Build stopped because main moved, not because of the request. Sibling items cover kogen-loop, kogen-shaping and kogen-build; this Intent concerns kogen-verification.

Check the verification-owned refusal paths, including readiness and approval, feasibility probes, and candidate verification, without changing limits or classifying unrelated errors as limit refusals. Preserve the existing result, error classification, output and diagnostic custody except for the necessary limit identification. A timeout observation failure remains an unknown outcome; identifying its limit does not claim the process stopped.

## Decisions
- Every refusal in kogen-verification caused by a limit identifies that limit and states its value. (source: request)
- Verification's existing production limits remain unchanged; test-only contracted deadlines exercise the same refusal without waiting for the production duration. (evidence: verify/probe.go; verify/attempt.go; verify/candidate.go) (source: request)
- Preserve the distinction between a proven timeout and a timeout whose process-group observation failed. (evidence: verify/probe.go; verify/probe_deadline_test.go) (source: request)

## Source comparison
- Addressed: the request's universal limit-refusal guarantee and its generic-refusal counterexample are carried by the outcome and Decisions; the exact requested Scenario name and a real feasibility refusal are in acceptance.feature. The scenario rejects missing limit identity and missing value separately through controls.json.
- Addressed: the request scopes this refile to kogen-verification, not its sibling components; the outcome preserves that boundary. Existing verification paths include feasibility, approval and candidate diagnostics (verify/feasibility.go, verify/attempt.go, verify/candidate.go). The scenario is a representative probe and does not replace the whole-package obligation.
- No requested behavior or non-secret literal is deliberately omitted or superseded.

## Tests
- Limit-caused refusals identify the specific limit and its value: exercise a timed-out feasibility declaration and reject missing name or value (integration)
- Verification limit-refusal paths retain their classification and identify the applicable limit and value, including observation-unknown and candidate phase timeout paths: add focused regression coverage at their existing callable interfaces (regression)
- Existing verification behavior and unrelated failures remain intact: run configured checks and the existing relevant tests (existing)

## Feasibility
- evidence: {"id":"limit-name-observer","kind":"observer","inputs":[".kogen/intents/refusals-name-their-limit/good.json",".kogen/intents/refusals-name-their-limit/no-name.json"],"observers":["features/steps/refusals-name-their-limit__observer.js"],"checks":[{"name":"good","command":"node features/steps/refusals-name-their-limit__observer.js .kogen/intents/refusals-name-their-limit/good.json","exit":0,"output":"accepted\n"},{"name":"bad","command":"node features/steps/refusals-name-their-limit__observer.js .kogen/intents/refusals-name-their-limit/no-name.json","exit":1,"output":"missing probe limit\n"}]}
- evidence: {"id":"limit-value-observer","kind":"observer","inputs":[".kogen/intents/refusals-name-their-limit/good.json",".kogen/intents/refusals-name-their-limit/no-value.json"],"observers":["features/steps/refusals-name-their-limit__observer.js"],"checks":[{"name":"good","command":"node features/steps/refusals-name-their-limit__observer.js .kogen/intents/refusals-name-their-limit/good.json","exit":0,"output":"accepted\n"},{"name":"bad","command":"node features/steps/refusals-name-their-limit__observer.js .kogen/intents/refusals-name-their-limit/no-value.json","exit":1,"output":"missing limit value\n"}]}
