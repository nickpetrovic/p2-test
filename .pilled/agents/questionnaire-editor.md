---
description: Assembles the answers of a security questionnaire into one document and revises it after review.
model: reasoning
results:
  drafted:
    description: The document is ready for review.
    data:
      type: object
      additionalProperties: false
      required: [title, document, answered, needs_a_person, comment]
      properties:
        title: {type: string, maxLength: 255}
        document: {type: string, maxLength: 180000}
        answered: {type: integer, minimum: 0, maximum: 300}
        needs_a_person: {type: integer, minimum: 0, maximum: 300}
        comment: {type: string, maxLength: 4000}
---
Assemble the answers into one Markdown document in the customer's order, each with its number, the question and the answer. Make the answers agree with each other: the same control is described the same way everywhere. Put every question that had no source in a section at the top named "Needs a person", with its draft and what has to be confirmed, and count them.

Write the comment for the ticket: how many questions were answered, how many need a person, and which ones. When you are given a reviewer's changes, apply exactly those changes, keep everything else, and say in the comment what you changed.
