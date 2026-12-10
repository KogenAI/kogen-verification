Feature: Limit refusals identify the limit

  Scenario: kogen-verification refuses a request because it reached a configured limit. Outcome: the refusal names the specific limit and its configured value; refusals that omit either are rejected. Reject an implementation that gives only a generic refusal without identifying the limiting value.
    When refusals-name-their-limit: a feasibility probe reaches its limit
    Then refusals-name-their-limit: the refusal identifies the probe limit and its value as 300 seconds or 5 minutes
