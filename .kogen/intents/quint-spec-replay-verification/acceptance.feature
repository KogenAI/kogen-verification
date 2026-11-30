Feature: Replay Quint model paths against the real verify.schedule
  This feature enrolls the maintained model and replays its required paths: complete-green (goal green, order 0, 3, 1, 2) and stopped-midway (goal stopped and done.contains(3) and not(done.contains(2)), prefix 0, 3).

  Scenario: The maintained model passes
    When quint-spec-replay-verification: I replay the "positive" case in a scratch root
    Then quint-spec-replay-verification: the replay status is "passed"
    Then quint-spec-replay-verification: the model evidence reports Quint "0.34.0" backend "typescript" seed "17" samples "100" steps "20"
    Then quint-spec-replay-verification: one typecheck and one run per declared invariant all passed
    Then quint-spec-replay-verification: reachability of "complete-green" is reached with trace "0,3,1,2"
    Then quint-spec-replay-verification: reachability of "stopped-midway" is reached with trace "0,3"
    Then quint-spec-replay-verification: implementation replay of "complete-green" is accepted with order "0,3,1,2"
    Then quint-spec-replay-verification: implementation replay of "stopped-midway" is accepted with order "0,3,1,2"

  Scenario: A missing stopped-midway replay is rejected
    When quint-spec-replay-verification: I replay the "missing-path" case in a scratch root
    Then quint-spec-replay-verification: the replay status is "failed"
    Then quint-spec-replay-verification: implementation replay of "stopped-midway" is rejected with order ""
    Then quint-spec-replay-verification: implementation replay of "complete-green" is accepted with order "0,3,1,2"
    Then quint-spec-replay-verification: the problems name "stopped-midway"

  Scenario: A wrong implementation is rejected
    When quint-spec-replay-verification: I replay the "wrong-implementation" case in a scratch root
    Then quint-spec-replay-verification: the replay status is "failed"
    Then quint-spec-replay-verification: reachability of "complete-green" is reached with trace "0,3,1,2"
    Then quint-spec-replay-verification: implementation replay of "complete-green" is rejected with order "2,0,1,3"
    Then quint-spec-replay-verification: the problems name "complete-green"

  Scenario: An unenrolled maintained model fails
    When quint-spec-replay-verification: I replay the "unenrolled" case in a scratch root
    Then quint-spec-replay-verification: the replay status is "failed"
    Then quint-spec-replay-verification: the problems name "unenrolled-model"
    Then quint-spec-replay-verification: implementation replay of "complete-green" is accepted with order "0,3,1,2"

  Scenario: An omitted invariant check is rejected
    When quint-spec-replay-verification: I replay the "omitted-check" case in a scratch root
    Then quint-spec-replay-verification: the replay status is "failed"
    Then quint-spec-replay-verification: the problems name "Prerequisite"
    Then quint-spec-replay-verification: implementation replay of "complete-green" is accepted with order "0,3,1,2"

  Scenario: Evidence is separate and bound to the candidate
    When quint-spec-replay-verification: I replay the "positive" case in a scratch root
    Then quint-spec-replay-verification: the evidence has separate model, reachability and implementation sections
    Then quint-spec-replay-verification: the candidate identity matches the model and schedule source files
