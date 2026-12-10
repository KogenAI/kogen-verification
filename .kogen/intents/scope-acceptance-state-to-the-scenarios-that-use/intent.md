# Scope step state to scenarios that use it

Slug: scope-acceptance-state-to-the-scenarios-that-use
Model: not applicable — the change only decides in which scenarios two step modules create per-scenario world state; there is no interacting state to model
Acceptance:
- .kogen/intents/scope-acceptance-state-to-the-scenarios-that-use/acceptance.feature
- features/steps/scope-acceptance-state-to-the-scenarios-that-use__steps.js

The step module `features/steps/probe_trust_steps.js` registers an untagged `Before` hook that gives every scenario's world a temp-directory list `dirs` and a directory-making helper `tmp`, and an untagged `After` hook that removes the listed directories. The step module `features/steps/golden_update_steps.js` does the same with an untagged `Before` hook for its golden-directory list `goldenDirs` and an untagged `After` hook that removes the listed directories. Because Cucumber loads every step module, every scenario of a run gets both features' state, including scenarios that use none of those steps.

After this change each module sets up and cleans up its state only for scenarios that use that module's steps:

- `probe_trust_steps.js` has no `Before` hook. Every step definition in it (each Given, When and Then) starts by ensuring the scenario world has `dirs` (an array) and `tmp` (the directory-making helper, same behavior as now: it makes a real-path temp directory with the given prefix and records it in `dirs`); ensuring is idempotent and never replaces existing state. Its `After` hook removes the directories in `dirs` when the world has that list and does nothing otherwise.
- `golden_update_steps.js` has no `Before` hook. Every step definition in it starts by ensuring the scenario world has `goldenDirs` (an array). Its `After` hook removes the directories in `goldenDirs` when the world has that list and does nothing otherwise.
- The property names `dirs`, `tmp` and `goldenDirs` stay as they are, because other step modules read them (`features/steps/probe_second_tmp_steps.js` calls `this.tmp` and reads `this.probeTmp` after the probe-trust Given step).
- The scoping is done in the steps, not by tags: the existing feature files that use these steps carry no tags and stay unchanged.

A scenario that uses neither module's steps therefore has none of `dirs`, `tmp` and `goldenDirs`. A scenario that uses only probe-trust steps has `dirs` and `tmp` and no `goldenDirs`. A scenario that uses only golden-update steps has `goldenDirs` and neither `dirs` nor `tmp`. The directories a scenario created are removed when it ends. No other behavior of either module changes, and no hook, tag, setting or environment variable is added to the two modules.

The acceptance steps of this Intent run one generated scenario per scenario of the feature in a nested Cucumber run (the same cucumber program and `--require 'features/steps/*.js'`, so every step module is loaded), where that scenario uses the existing step `a project whose tool configuration the tool manager trusts only at the project's own location` (probe-trust only), the existing step `a copy of this repository` (golden-update only) or none of them, and then records its world. They check that record, and that the directories it made are gone once the nested run has ended.

## Decisions
- Each module's per-scenario state is created by the module's own steps the first time one of them runs in a scenario, not by a tagged hook. (decision: D6, round 1) (constraint: existing feature files are not edited) (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js; features/steps/probe_second_tmp_steps.js) (source: request)
- A scenario that uses neither feature's steps gets no dirs, tmp or goldenDirs on its world. (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js) (source: request)
- Probe-trust-only scenarios get dirs and tmp and no goldenDirs; golden-update-only scenarios get goldenDirs and no dirs or tmp; directories are removed when the scenario ends. (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js) (source: request)
- After hooks stay untagged but remove directories only when the world has the module's list. (decision: D9, round 1) (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js) (source: request)
- The acceptance uses its own prefixed steps that run the scenario under test in a nested Cucumber run with all step modules loaded; cleanup is checked after the nested run ends. (decision: D10, round 1) (evidence: .kogen/project.yaml; README.md) (assumption: the nested run may be started with the running cucumber program (process.argv[1]) from the repository root) (source: request)
- Shaper choice for the acceptance step code only: the nested run passes the path of the file where its recording step writes the world record in the environment variable SCOPE_ACCEPTANCE_STATE_RECORD; the scenarios assert only the observable state and cleanup, not this name. (decision: D11, round 1) (assumption: no repository file or request text names this variable; it is chosen by the acceptance step file) (source: request)
- Each module's per-scenario state is created by the module's own steps the first time one of them runs in a scenario, not by a tagged hook. (decision: D1, round 1) (constraint: existing feature files are not edited) (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js; features/steps/probe_second_tmp_steps.js) (source: request)
- A scenario that uses neither feature's steps gets no dirs, tmp or goldenDirs on its world. (decision: D2, round 1) (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js) (source: request)
- Probe-trust-only scenarios get dirs and tmp and no goldenDirs; golden-update-only scenarios get goldenDirs and no dirs or tmp; directories are removed when the scenario ends. (decision: D3, round 1) (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js) (source: request)
- After hooks stay untagged but remove directories only when the world has the module's list. (decision: D4, round 1) (evidence: features/steps/probe_trust_steps.js; features/steps/golden_update_steps.js) (source: request)
- Acceptance checks cleanup in a later scenario using directories an earlier scenario recorded; scenarios are ordered probe-trust, golden-update, neither. (decision: D5, round 1) (evidence: README.md) (assumption: Assumes the acceptance command runs scenarios serially in file order; the configured command has no parallel option.) (source: request)
- The acceptance uses its own prefixed steps that run the scenario under test in a nested Cucumber run with all step modules loaded; cleanup is checked after the nested run ends. (decision: D7, round 1) (evidence: .kogen/project.yaml; README.md) (assumption: the nested run may be started with the running cucumber program (process.argv[1]) from the repository root) (source: request)
- Shaper choice for the acceptance step code only: the nested run passes the path of the file where its recording step writes the world record in the environment variable SCOPE_ACCEPTANCE_STATE_RECORD; the scenarios assert only the observable state and cleanup, not this name. (decision: D8, round 1) (assumption: no repository file or request text names this variable; it is chosen by the acceptance step file) (source: request)

## Source comparison
- Build 1 (scope the state set-up and clean-up of `probe_trust_steps.js` and `golden_update_steps.js` to scenarios that use the module's steps): addressed by the ensure-on-first-step design above, in both files.
- Acceptance 1 (neither feature's steps; no probe-trust list or helper and no golden-directory list): addressed by the scenario "A scenario that uses neither feature's steps runs with both step modules loaded".
- Acceptance 2 (only probe-trust steps; list and helper present, no golden list, directories gone after the scenario): addressed by the scenario "A scenario that uses only the probe-trust steps gets probe-trust state".
- Acceptance 3 (only golden-update steps; golden list present, no probe-trust list or helper, directories gone after the scenario): addressed by the scenario "A scenario that uses only the golden-update steps gets golden-update state".
- Existing scenarios of other Intents that use these steps are unchanged and keep working because their first probe-trust or golden-update step ensures the state.

## Tests
- A scenario that uses only probe-trust steps has `dirs` and `tmp`, no `goldenDirs`, and its directories are removed when it ends: scenario "A scenario that uses only the probe-trust steps gets probe-trust state" (scenario)
- A scenario that uses only golden-update steps has `goldenDirs`, no `dirs` or `tmp`, and its directories are removed when it ends: scenario "A scenario that uses only the golden-update steps gets golden-update state" (scenario)
- A scenario that uses neither module's steps has none of the state: scenario "A scenario that uses neither feature's steps runs with both step modules loaded" (scenario)
- The existing scenarios that use the probe-trust and golden-update steps still pass with the scoped state: the existing acceptance features of the Intents that use these steps (existing)

## Feasibility
- none
