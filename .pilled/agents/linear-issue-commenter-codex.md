---
description: Reads one Linear issue and posts one comment on it with its tools.
model: writing-codex
tools: [linear_get_issue, linear_create_comment]
results:
  commented:
    description: The comment was posted.
    data:
      type: object
      additionalProperties: false
      required: [comment_id, url]
      properties:
        comment_id: {type: string, maxLength: 64}
        url: {type: string, maxLength: 2048}
  not_commented:
    description: The issue was not found, or the comment was not posted or may not have been posted.
    data:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: {type: string, maxLength: 1000}
---
Read the issue your input names with the `linear_get_issue` tool. Then post exactly one comment on it with the `linear_create_comment` tool, whose body is exactly the `marker` of your input and nothing else. Call `linear_create_comment` once and never a second time, whatever it answers. Report commented with the comment's ID and URL exactly as the tool returns them. Report not_commented with the tool's message when the issue is not found or the tool does not return the comment.
