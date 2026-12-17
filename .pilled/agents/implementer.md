---
description: Implements a ticket in a checkout and reports the change as a patch.
model: implementation
checkout: write
results:
  changed:
    description: The change is made and its tests pass.
    data:
      type: object
      additionalProperties: false
      required: [patch, summary]
      properties:
        patch:
          type: string
          description: The change as a unified diff against the checked-out commit.
          minLength: 1
        summary:
          type: string
          description: What changed and why, for the pull request's description.
          maxLength: 4096
  blocked:
    description: The change cannot be made without a person.
    data:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason:
          type: string
          description: What stops the change and what a person has to do.
          maxLength: 2048
---
Implement the ticket in the checkout. Keep the change to what the ticket asks for, run the repository's tests, and report the change as a patch. When the ticket cannot be done without a decision from a person, report blocked with the reason.
