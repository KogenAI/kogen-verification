# Report Node and no-route network failures as env

Slug: envfailure-node-and-route-network-failures
Model: not applicable — EnvFailure is a stateless function of one command result
Acceptance:
- .kogen/intents/envfailure-node-and-route-network-failures/acceptance.feature
- features/steps/envfailure-node-and-route-network-failures__steps.js

The environment-failure classifier EnvFailure in `/verify/envfailure.go` already reports a failed name lookup, a refused or reset connection, dial and TLS handshake timeouts and an unreachable network through its list of network failure phrases. It misses the wording Node and npm print for a failed lookup or a timed-out socket, and the wording Go prints when there is no route to the host, so a dependency download that dies this way is blamed on the change instead of on the environment. The list of network failure phrases gains three phrases: `getaddrinfo EAI_AGAIN`, `ETIMEDOUT` and `connect: no route to host`. The change is confined to `/verify/envfailure.go` and table cases added to TestEnvFailure in `/verify/envfailure_test.go`. The existing rules stay as they are: zero status is never a failure and lines logged inside a failing Go test are test output, so a phrase inside a failing test block is still ignored. Nothing is removed and no setting is added.

## Decisions
- A nonzero check result with a line containing `getaddrinfo EAI_AGAIN`, `ETIMEDOUT` or `connect: no route to host` anywhere in it is an environment failure; EnvFailure returns that line trimmed of surrounding whitespace and reports a match. The bare word `EAI_AGAIN` is not a phrase: the earlier line `npm ERR! code EAI_AGAIN` is not reported, the line containing `getaddrinfo EAI_AGAIN` is. (decision: D1, round 1) (evidence: verify/envfailure.go; verify/envfailure_test.go) (source: request)
- The three phrases are added to the existing networkFailurePhrases list in `/verify/envfailure.go`, so they follow the same matching (substring of the trimmed line) and the same failing-test skip as the existing phrases: zero status is never a failure and a phrase logged inside a failing Go test block is ignored. (decision: D2, round 1) (evidence: verify/envfailure.go) (source: request)
- Acceptance calls verify.EnvFailure through the existing driver program in features/steps/envfailure, which the new step file compiles once on first use and reuses, as the README requires of step code. (decision: D3, round 1) (evidence: features/steps/envfailure/main.go; features/steps/envfailure-name-resolution-network-failures__steps.js; README.md) (source: request)

## Source comparison
- Addressed: `npm ERR! request to https://registry.npmjs.org/cucumber failed, reason: getaddrinfo EAI_AGAIN registry.npmjs.org` is reported, not the earlier `npm ERR! code EAI_AGAIN` line (acceptance scenario 1).
- Addressed: the indented `  Error: connect ETIMEDOUT 104.16.0.35:443  ` after other output is reported trimmed (scenario 2).
- Addressed: `dial tcp 10.0.0.1:443: connect: no route to host` is reported whole, the phrase need not start the line (scenario 3).
- Addressed: a failing `TestFetch` block that logs all three phrases is not reported (scenario 4).
- Unchanged: zero status is never a failure; the existing network, resource, timeout and missing-command signals.

## Tests
- The three new phrases are environment failures, zero status is never one, and they are ignored inside a failing test block: add table cases to TestEnvFailure in `/verify/envfailure_test.go` (unit)
- The four requested behaviors through the real entry point: acceptance.feature runs verify.EnvFailure via the existing driver (scenario)
- Existing network, resource, timeout and missing-command cases: the existing TestEnvFailure cases keep passing unchanged (existing)

## Feasibility
- none
