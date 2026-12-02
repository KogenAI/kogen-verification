# Remove read-only modules from private probe homes

Slug: verify-clean-private-probe-modules
Model: not applicable — the change is disposal of one filesystem tree on return, not a change to the probe lifecycle.
Acceptance:
- .kogen/intents/verify-clean-private-probe-modules/acceptance.feature
- features/steps/verify-clean-private-probe-modules__steps.js
- features/steps/verify-clean-private-probe-modules__driver/main.go

Replace the unchecked deferred `os.RemoveAll(home)` in `verify.Probe.Run`. Remove the home allocated by this invocation even when a generated file's containing module directory is 0555. Leave process settlement, result construction, environment, scratch, private Hex home and temporary-directory lifetimes unchanged. This is not a scavenger for old homes. Run native Verify and fresh independent Review against the exact implementation candidate; shaping controls are not those release gates.

## Decisions
- Limit permission repair to real directories in this run's owned home. Do not follow symbolic links, change a caller-owned cache or widen permissions on the home's parent. (decision: D1, round 1) (evidence: verify/probe.go) (source: request)
- Dispose of the owned home on return after process settlement, including unsuccessful probes. Preserve the command's exit, output, timeout and evidence accounting and any original Run error. (decision: D2, round 1) (evidence: verify/probe.go; verify/probe_sweep_test.go) (source: request)
- If owned-home cleanup genuinely cannot complete, the existing probe diagnostics identify that exact leftover path and cause while preserving the probe result. Use Probe.Log via the nil-safe structured run logger; do not append cleanup messages to combined command output or add a new diagnostic on successful removal. (decision: D3, round 1) (evidence: verify/probe.go; verify/env.go; verify/probe_sweep_test.go) (source: request)

## Source comparison
- Addressed: request item 1 and [the reported defer](https://github.com/KogenAI/kogen-verification/blob/80b8ae005a889a42c20a4d0e7728e2fd6a964150/verify/probe.go#L245-L260) map to the ordinary-exit regression. An unprivileged baseline run directly read the generated file after Run returned. The scenario checks the entire observed home, not just the generated file.
- Addressed: item 2 maps to the unsuccessful-exit scenario; it observes the module at the probe's sweep event, then the filesystem after return, including linked cache data and permissions. Existing interrupted-return coverage remains in place (evidence: verify/evidence_test.go).
- Addressed: item 3 maps to the denied-parent scenario. Its runner owns an isolated temporary parent; the probe can remove children within its home but not unlink the home from that parent. Result and evidence travel separately from the diagnostic. Native Verify and independent Review are candidate-bound delivery gates, not simulated by a step.
- Superseded: silently ignoring failure to dispose of this home. [Studio revision 27](https://app.kogen.studio/workspaces/optimum/projects/studio/issues/acd8988f-a535-4723-894e-85e292c4ba9e?revision=27) reports 4.952 GiB recovered from 97 old homes; these are incident measurements, not cleanup targets or fixture sizes. No requested behavior omitted or conflicting.

## Tests
- A generated file in a read-only module no longer strands the owned home: add a real Probe.Run regression beside the home-removal tests in verify/evidence_test.go (regression)
- Nonzero exit preserves command results and evidence while removing only settled owned data: cover this return and the external link target in the same filesystem probe test (integration)
- Unremovable home is diagnosed without replacing the command result: add a confined permission-denial case with a collecting Probe.Log (integration)
- Existing interruption and sweep accounting stay intact: retain TestShapeProbeMinimalEnvironmentHomeIsRemovedOnEveryReturn and TestProbeSweepsEscapedChildAndPreservesAccounting (existing)

## Feasibility
- Local integration uses the repository Go toolchain, POSIX shell and ordinary owner permissions. No Go module download inside the tested command: the fixture writes the module shape locally. Calling Probe.Run(context.Background(), sys.New()) on the baseline returned status 0, timed_out false, output `command complete\n`, input_changes `["input"]` and nil error. Reading the generated file from that same home after return succeeded (probe: exit 0, 4.4 s).
- evidence: {"id":"home-observer","kind":"observer","inputs":["features/steps/verify-clean-private-probe-modules__driver/main.go"],"observers":["features/steps/verify-clean-private-probe-modules__steps.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/verify-clean-private-probe-modules__steps.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/verify-clean-private-probe-modules__steps.js bad","exit":1,"output":"rejected\n"}]}
