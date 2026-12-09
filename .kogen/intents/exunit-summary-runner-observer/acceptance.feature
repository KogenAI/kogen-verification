Feature: The runner observer reads the ExUnit summary
  This feature checks the runner-observer result that the accounting of an acceptance report attaches to a failed step whose message embeds an ExUnit summary line.

  Scenario: A failed step embeds the passing ExUnit summary "12 tests, 0 failures"
    When exunit-summary-runner-observer: a step fails with the message "Required test; exit 0\nFinished in 0.1 seconds\n12 tests, 0 failures\n"
    Then exunit-summary-runner-observer: the runner-observer result is "the step failed although the test runner reported a passing run: 12 tests, 0 failures"

  Scenario: A failed step embeds the ExUnit summary "5 tests, 0 failures, 3 invalid"
    When exunit-summary-runner-observer: a step fails with the message "Required test; exit 0\nFinished in 0.1 seconds\n5 tests, 0 failures, 3 invalid\n"
    Then exunit-summary-runner-observer: the runner-observer result reports 3 invalidated tests, quotes "5 tests, 0 failures, 3 invalid" and does not report a passing run

  Scenario: A failed step embeds the ExUnit summary "7 tests, 1 failure" and then, from a rerun, "7 tests, 0 failures"
    When exunit-summary-runner-observer: a step fails with the message "7 tests, 1 failure\nRerun\n7 tests, 0 failures\n"
    Then exunit-summary-runner-observer: the runner-observer result is "the step failed although the test runner reported a passing run: 7 tests, 0 failures"

  Scenario: A failed step embeds the failing ExUnit summary "4 tests, 2 failures"
    When exunit-summary-runner-observer: a step fails with the message "Required test; exit 1\nFinished in 0.1 seconds\n4 tests, 2 failures\n"
    Then exunit-summary-runner-observer: the runner-observer result is empty
