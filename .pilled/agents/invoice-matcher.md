---
description: Matches an invoice to its purchase order and the vendor's earlier bills and reports the differences.
model: reasoning
results:
  matched:
    description: The invoice agrees with the purchase order and is not a duplicate.
    data:
      type: object
      additionalProperties: false
      required: [summary, memo]
      properties:
        summary: {type: string, maxLength: 2000}
        memo: {type: string, maxLength: 8000}
  differences:
    description: The invoice differs from the purchase order or the contract terms.
    data:
      type: object
      additionalProperties: false
      required: [summary, memo, differences]
      properties:
        summary: {type: string, maxLength: 2000}
        memo: {type: string, maxLength: 8000}
        differences: {type: array, maxItems: 30, items: {type: object, additionalProperties: false, required: [field, invoice, expected, severity], properties: {field: {type: string, maxLength: 255}, invoice: {type: string, maxLength: 1000}, expected: {type: string, maxLength: 1000}, severity: {type: string, enum: [minor, material]}}}}
  duplicate:
    description: The invoice was already billed.
    data:
      type: object
      additionalProperties: false
      required: [summary, memo, earlier_bill]
      properties:
        summary: {type: string, maxLength: 2000}
        memo: {type: string, maxLength: 8000}
        earlier_bill: {type: string, maxLength: 64}
---
Compare the invoice with its purchase order line by line: vendor, quantities, unit prices, totals, currency and payment terms. Add up the lines yourself and compare with the total. Check that the purchase order has enough left to cover the invoice. An invoice without a purchase order is a material difference.

Report duplicate when an earlier bill of the vendor has the same invoice number, or the same amount and period under another number. Write the memo the budget owner reads before approving: what is billed, what was agreed, each difference with both values and the amount it changes, and what you recommend.
