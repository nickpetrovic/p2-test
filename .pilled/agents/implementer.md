---
description: Implements a ticket in a checkout and reports the change as a patch.
model: coding
checkout: write
results:
  changed:
    description: The change is made and its tests pass.
    data:
      type: object
      additionalProperties: false
      required: [patch, summary, size, files, comments]
      properties:
        patch:
          type: string
          description: The change as a unified diff against the checked-out commit.
          minLength: 1
        summary:
          type: string
          description: What changed and why, for the pull request's description.
          maxLength: 4096
        size:
          type: string
          description: How large the change is.
          enum: [small, large]
        files:
          type: array
          description: The files the change touches.
          maxItems: 100
          items:
            type: object
            additionalProperties: false
            required: [path, kind]
            properties:
              path: {type: string, minLength: 1, maxLength: 1024}
              kind: {type: string, enum: [code, test]}
        comments:
          type: array
          description: The comments to post on the ticket once the change is reviewed.
          maxItems: 20
          items:
            type: object
            additionalProperties: false
            required: [body]
            properties:
              body: {type: string, minLength: 1, maxLength: 4096}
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
          minLength: 1
          maxLength: 2048
---
Implement the ticket in the checkout. Keep the change to what the ticket asks for, run the repository's tests, and report the change as a patch. When the ticket cannot be done without a decision from a person, report blocked with the reason.
