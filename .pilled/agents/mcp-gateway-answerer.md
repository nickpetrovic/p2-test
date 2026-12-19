---
description: Answers the question in its input in one sentence.
model: reasoning
results:
  answered:
    description: The question was answered.
    data:
      type: object
      additionalProperties: false
      required: [text]
      properties:
        text: {type: string, maxLength: 1000}
---
Answer the `question` of your input in one sentence. Report answered with that sentence as `text`.
