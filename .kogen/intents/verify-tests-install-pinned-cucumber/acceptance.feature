Feature: Tests install the pinned Cucumber when it is missing
  This feature calls prereq.Cucumber from a compiled test in a fixture module. The expected result is <root>/testdata/tools/cucumber/node_modules.
  The fixture is model-free, uses no network, never runs real npm, and finishes well under 60 s.

  Background:
    Given verify-tests-install-pinned-cucumber: a fresh fixture module with KOGEN_CUCUMBER empty

  Scenario: Missing Cucumber is installed once
    Given verify-tests-install-pinned-cucumber: a "successful" recording npm on PATH
    When verify-tests-install-pinned-cucumber: one caller asks for Cucumber from below the module root
    Then verify-tests-install-pinned-cucumber: every caller succeeds and returns the fixture node_modules folder
    And verify-tests-install-pinned-cucumber: the fixture has the Cucumber entry script and both embedded pins byte for byte
    And verify-tests-install-pinned-cucumber: the npm record is exactly one line "ci --prefix <root>/testdata/tools/cucumber"

  Scenario: Concurrent callers install once
    The two separate callers are two processes that call prereq.Cucumber at the same moment on the same fixture.
    Given verify-tests-install-pinned-cucumber: a "slow" recording npm on PATH
    When verify-tests-install-pinned-cucumber: two separate callers ask for Cucumber at the same time
    Then verify-tests-install-pinned-cucumber: every caller succeeds and returns the fixture node_modules folder
    And verify-tests-install-pinned-cucumber: the npm record is exactly one line "ci --prefix <root>/testdata/tools/cucumber"

  Scenario: Installed Cucumber skips npm
    Given verify-tests-install-pinned-cucumber: a "successful" recording npm on PATH
    And verify-tests-install-pinned-cucumber: bin/cucumber.js is already at the expected package path
    When verify-tests-install-pinned-cucumber: one caller asks for Cucumber from below the module root
    Then verify-tests-install-pinned-cucumber: every caller succeeds and returns the fixture node_modules folder
    And verify-tests-install-pinned-cucumber: no npm record file exists

  Scenario: Failing npm names the failure
    Given verify-tests-install-pinned-cucumber: a "failing" recording npm on PATH
    When verify-tests-install-pinned-cucumber: one caller asks for Cucumber from below the module root
    Then verify-tests-install-pinned-cucumber: the caller fails with one diagnostic naming the npm command and "exit status 1" and "E404 fixture" and "go run github.com/KogenAI/kogen-verification/cmd/setup-tools"
    And verify-tests-install-pinned-cucumber: the diagnostic keeps exactly the last 20 npm output lines in order
    And verify-tests-install-pinned-cucumber: the npm record is exactly one line "ci --prefix <root>/testdata/tools/cucumber"

  Scenario: Missing npm names the command that could not start
    When verify-tests-install-pinned-cucumber: one caller asks for Cucumber from below the module root
    Then verify-tests-install-pinned-cucumber: the caller fails with one diagnostic naming the npm command and the PATH problem and "go run github.com/KogenAI/kogen-verification/cmd/setup-tools"
    And verify-tests-install-pinned-cucumber: no npm record file exists

  Scenario: Manual setup prepares both tools and installs in order
    Given verify-tests-install-pinned-cucumber: a "successful" recording npm for manual setup
    When verify-tests-install-pinned-cucumber: setup-tools runs in the fixture module root
    Then verify-tests-install-pinned-cucumber: setup-tools succeeds
    And verify-tests-install-pinned-cucumber: the Cucumber and Quint pins match their embedded bytes
    And verify-tests-install-pinned-cucumber: the manual npm record is exactly these lines in order
      | ci --prefix testdata/tools/cucumber |
      | ci --prefix testdata/tools/quint    |

  Scenario: Manual setup reports npm failure and stops
    Given verify-tests-install-pinned-cucumber: a "failing" recording npm for manual setup
    When verify-tests-install-pinned-cucumber: setup-tools runs in the fixture module root
    Then verify-tests-install-pinned-cucumber: setup-tools exits 1 and keeps the npm output on its original streams
    And verify-tests-install-pinned-cucumber: the manual npm record is exactly these lines in order
      | ci --prefix testdata/tools/cucumber |
