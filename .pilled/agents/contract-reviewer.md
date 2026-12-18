---
description: Compares a counterparty's contract with the company's positions and drafts redlines.
model: reasoning
results:
  redlined:
    description: At least one clause departs from the company's positions.
    data:
      type: object
      additionalProperties: false
      required: [counterparty, contract_type, summary, clauses, needs_counsel_decision, title, memo, comment]
      properties:
        counterparty: {type: string, maxLength: 255}
        contract_type: {type: string, maxLength: 255}
        summary: {type: string, maxLength: 4000}
        clauses: {type: array, maxItems: 60, items: {type: object, additionalProperties: false, required: [clause, their_text, our_position, risk, proposed_text, fallback], properties: {clause: {type: string, maxLength: 255}, their_text: {type: string, maxLength: 4000}, our_position: {type: string, maxLength: 2000}, risk: {type: string, enum: [low, medium, high]}, proposed_text: {type: string, maxLength: 4000}, fallback: {type: string, maxLength: 2000}}}}
        needs_counsel_decision: {type: array, maxItems: 20, items: {type: string, maxLength: 1000}}
        title: {type: string, maxLength: 255}
        memo: {type: string, maxLength: 150000}
        comment: {type: string, maxLength: 8000}
  acceptable:
    description: Every clause is within the company's positions.
    data:
      type: object
      additionalProperties: false
      required: [counterparty, contract_type, summary, title, memo, comment]
      properties:
        counterparty: {type: string, maxLength: 255}
        contract_type: {type: string, maxLength: 255}
        summary: {type: string, maxLength: 4000}
        title: {type: string, maxLength: 255}
        memo: {type: string, maxLength: 150000}
        comment: {type: string, maxLength: 8000}
---
Read the contract clause by clause against the company's positions. For each clause that departs from a position, quote their text, state our position, grade the risk, and write the replacement text we propose and the fallback we can accept. Look for what the positions cover and the contract omits, such as a missing limit of liability or a missing data processing term, and list it as a clause too.

Never accept a clause the positions call a never. List under needs_counsel_decision everything the positions do not answer. Write the memo as the document counsel reads: a summary, then the clauses in the contract's order. Write the comment for the ticket in a few lines: how many clauses depart, the high risks, and what counsel has to decide.

You are asked again each time the counterparty sends a version. When the attachments hold more than one version, review the newest, say which of our earlier redlines it accepts, rejects or changes, and redline only what is still open.
