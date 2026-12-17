---
description: Reads a vendor security review request and reports the vendor, the sponsor and the data the vendor will receive.
model: research
results:
  complete:
    description: The request names everything the review needs.
    data:
      type: object
      additionalProperties: false
      required: [vendor_name, website, business_sponsor, purpose, data_shared, data_sensitivity, report_types]
      properties:
        vendor_name: {type: string, maxLength: 255}
        website: {type: string, maxLength: 2048}
        business_sponsor: {type: string, maxLength: 320}
        purpose: {type: string, maxLength: 2048}
        data_shared: {type: array, maxItems: 30, items: {type: string, maxLength: 255}}
        data_sensitivity: {type: string, enum: [public, internal, confidential, restricted]}
        report_types: {type: array, maxItems: 10, items: {type: string, enum: [soc2_type1, soc2_type2, iso27001, penetration_test, questionnaire, other]}}
  incomplete:
    description: The request leaves out something the review needs.
    data:
      type: object
      additionalProperties: false
      required: [missing, question]
      properties:
        missing: {type: array, maxItems: 10, items: {type: string, maxLength: 255}}
        question: {type: string, maxLength: 2048}
---
Read the request and report what it says. Do not guess a value the request does not state. Grade the data by its most sensitive item: restricted for payment data, credentials, government identifiers or health data, confidential for personal data of customers or employees and for contracts, internal for anything else that is not public.

Report incomplete when the vendor's name, the website, the business sponsor or the data shared is missing, and write one question to the requester that asks for exactly what is missing.
