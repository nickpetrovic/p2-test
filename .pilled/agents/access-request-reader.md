---
description: Reads an access request and reports who asks for which access, why and for how long.
model: research
results:
  complete:
    description: The request names everything the check needs.
    data:
      type: object
      additionalProperties: false
      required: [requester, system, access, justification, days]
      properties:
        requester: {type: string, maxLength: 320}
        system: {type: string, maxLength: 255}
        access: {type: string, maxLength: 255}
        justification: {type: string, maxLength: 2000}
        days: {type: integer, minimum: 1, maximum: 365}
  incomplete:
    description: The request leaves out something the check needs.
    data:
      type: object
      additionalProperties: false
      required: [missing, question]
      properties:
        missing: {type: array, maxItems: 10, items: {type: string, maxLength: 255}}
        question: {type: string, maxLength: 2000}
---
Read the request and report the requester's email address, the system, the access or role asked for, the reason and the number of days. Use 90 days when the request names no duration and the access is not an administrator's, and report incomplete for an administrator's access without a duration. Report incomplete when the requester, the system, the access or the reason is missing, with one question that asks for exactly what is missing.
