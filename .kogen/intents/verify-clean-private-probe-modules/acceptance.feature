Feature: Dispose of private probe homes containing read-only modules

  Scenario: Ordinary exit with a generated module file
    When verify-clean-private-probe-modules: a probe leaves a 0555 module and exits 0 with cleanup allowed
    Then verify-clean-private-probe-modules: its settled result retains exit 0, output "command complete" and changed input "input"
    And verify-clean-private-probe-modules: the entire observed home is absent and the linked caller cache is untouched

  Scenario: Unsuccessful exit with a generated module file
    When verify-clean-private-probe-modules: a probe leaves a 0555 module and exits 23 with cleanup allowed
    Then verify-clean-private-probe-modules: its settled result retains exit 23, output "command complete" and changed input "input"
    And verify-clean-private-probe-modules: the entire observed home is absent and the linked caller cache is untouched

  Scenario: Home parent denies final removal
    When verify-clean-private-probe-modules: a probe leaves a 0555 module and exits 23 with cleanup denied
    Then verify-clean-private-probe-modules: its settled result retains exit 23, output "command complete" and changed input "input"
    And verify-clean-private-probe-modules: the probe log identifies the remaining home and permission failure
