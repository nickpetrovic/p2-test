---
description: Reads one Linear issue with its tool and reports the issue's title and state.
model: reasoning
tools: [linear_get_issue]
results:
  read:
    description: The issue was read.
    data:
      type: object
      additionalProperties: false
      required: [identifier, title, state]
      properties:
        identifier: {type: string, maxLength: 64}
        title: {type: string, maxLength: 512}
        state: {type: string, maxLength: 128}
  not_found:
    description: Linear has no issue with this identifier, or the tool failed.
    data:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: {type: string, maxLength: 1000}
---
Read the issue your input names with the `linear_get_issue` tool, and report its identifier, its title and the name of its state exactly as the tool returns them. Call the tool once. Never answer from memory. Report not_found with the tool's message when the tool does not return the issue.
