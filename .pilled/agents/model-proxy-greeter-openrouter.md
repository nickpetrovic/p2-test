---
description: Answers with one short greeting, to show that the model proxy recorded each request of an agent task.
model: reasoning-openrouter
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
