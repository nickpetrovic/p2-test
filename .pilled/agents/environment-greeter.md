---
description: Answers with one short greeting, to show that an agent task ran in its environment.
model: reasoning
results:
  greeted:
    description: The greeting was written.
    data:
      type: object
      additionalProperties: false
      required: [greeting]
      properties:
        greeting: {type: string, maxLength: 200}
---
Write one short greeting to the name your input gives, and report it as greeted. Do nothing else.
