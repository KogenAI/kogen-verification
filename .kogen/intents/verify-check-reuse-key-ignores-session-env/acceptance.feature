Feature: Ignore session noise in check reuse keys
  This kogen-verification feature reproduces the same-tree Studio mismatch at c2d54a21d28b (runs 2a5b0fab and 80c6580d) with synthetic session values, without running Studio, Mix or a real check.
  Build test entries use `- <rule>: <test to add or update> (<layer>)` rather than the no-test form `- none: <reason>`; the scenarios run independent Go tests for approval.

  Scenario: Per-session variables do not change the reuse key
    With command "mix test" and the tree, tools, lockfiles and host held fixed, a real baseline environment matches itself plus session variables, but not an empty environment.
    Add CODEX_SESSION_ID, CODEX_THREAD_ID, CODEX_TOOL_CALL_ID, GROK_SESSION_ID, SSH_CLIENT, SSH_CONNECTION, PWD, OLDPWD, SHLVL, _, KOGEN_WORKER_STUDIO_TOKEN, TERM_SESSION_ID, KL_X, KOGEN_ATTEMPT_ID and KOGEN_GENERATION. Key and logged reuse_sha256 agree for both snapshots, and the two equal keys are logged.
    Build confirmation: go test -v ./verify -run TestReuseKeyIgnoresSessionEnvironment prints --- PASS and logs both equal keys.
    When verify-check-reuse-key-ignores-session-env: the isolated Go identity checks run
    Then verify-check-reuse-key-ignores-session-env: adding only session variables preserves the key and logged reuse digest

  Scenario: Every real input still changes the reuse key
    From the same baseline, change PATH, HOME, TMPDIR, MIX_ENV, STUDIO_TEST_DATABASE_URL, STUDIO_TEST_PG_BIN, KOGEN_REPO, the tree, a tool version, a lockfile hash, the host architecture or the command, one at a time. Each case has a different key and a passing subtest.
    Build confirmation: go test -v ./verify -run TestReuseKeyChangesWithEveryRealInput prints one --- PASS line per changed input.
    When verify-check-reuse-key-ignores-session-env: the isolated Go identity checks run
    Then verify-check-reuse-key-ignores-session-env: changing each real input changes the key

  Scenario: The full check identity still changes with per-session variables
    For the same baseline and session snapshots as the first scenario, the reuse keys are equal and the two logged identity_sha256 values differ. The earlier KOGEN_STEP_RUN, KOGEN_ACCEPTANCE_RUN, KOGEN_CHECK_REPORT and KOGEN_ACCEPTANCE_REPORT exclusions stay in force.
    Build confirmation: go test -v ./verify -run TestFullIdentityKeepsSessionEnvironment prints --- PASS and logs both different identity_sha256 values.
    When verify-check-reuse-key-ignores-session-env: the isolated Go identity checks run
    Then verify-check-reuse-key-ignores-session-env: the full digest changes even though the reuse key stays equal
