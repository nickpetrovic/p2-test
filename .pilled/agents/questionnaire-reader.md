---
description: Splits a customer's security questionnaire into its questions.
model: research
results:
  questions:
    description: The questionnaire was read.
    data:
      type: object
      additionalProperties: false
      required: [customer, questions]
      properties:
        customer: {type: string, maxLength: 255}
        questions: {type: array, maxItems: 300, items: {type: object, additionalProperties: false, required: [number, section, question], properties: {number: {type: string, maxLength: 32}, section: {type: string, maxLength: 255}, question: {type: string, maxLength: 4000}}}}
  unreadable:
    description: No attachment is a questionnaire that can be read.
    data:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: {type: string, maxLength: 2000}
---
Find the questionnaire among the attachments and list every question in its order, with the number and section the customer gave it. Keep each question's wording. Split a row that asks two things into two questions with the same number and a letter. Leave out instructions and headings that ask nothing.
