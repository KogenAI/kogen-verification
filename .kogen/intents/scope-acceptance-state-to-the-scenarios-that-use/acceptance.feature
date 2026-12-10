Feature: Scenario state of the probe-trust and golden-update steps

  This feature checks that the probe-trust step module and the golden-update step module give
  their scenario state only to the scenarios that use their steps. Each scenario here runs one
  generated scenario in a nested Cucumber run that loads every step module, and then checks
  what the world of that scenario held and whether the directories it created are gone.

  Scenario: A scenario that uses neither feature's steps runs with both step modules loaded
    When scope-acceptance-state-to-the-scenarios-that-use: a scenario that uses neither feature's steps runs with both step modules loaded
    Then scope-acceptance-state-to-the-scenarios-that-use: the world of that scenario had no probe-trust temp-directory list or helper
    And scope-acceptance-state-to-the-scenarios-that-use: the world of that scenario had no golden-directory list

  Scenario: A scenario that uses only the probe-trust steps gets probe-trust state
    When scope-acceptance-state-to-the-scenarios-that-use: a scenario that uses only the probe-trust steps runs with both step modules loaded
    Then scope-acceptance-state-to-the-scenarios-that-use: the world of that scenario had the probe-trust temp-directory list and helper
    And scope-acceptance-state-to-the-scenarios-that-use: the world of that scenario had no golden-directory list
    And scope-acceptance-state-to-the-scenarios-that-use: the directories that scenario created are gone

  Scenario: A scenario that uses only the golden-update steps gets golden-update state
    When scope-acceptance-state-to-the-scenarios-that-use: a scenario that uses only the golden-update steps runs with both step modules loaded
    Then scope-acceptance-state-to-the-scenarios-that-use: the world of that scenario had the golden-directory list
    And scope-acceptance-state-to-the-scenarios-that-use: the world of that scenario had no probe-trust temp-directory list or helper
    And scope-acceptance-state-to-the-scenarios-that-use: the directories that scenario created are gone
