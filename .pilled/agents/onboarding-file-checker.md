---
description: Checks whether a business applicant's file holds every document the onboarding policy requires.
model: research
tools: [sardine_read_documents]
results:
  complete:
    description: The file holds every required document.
    data:
      type: object
      additionalProperties: false
      required: [summary]
      properties:
        summary: {type: string, maxLength: 2000}
  missing:
    description: The file lacks a required document or holds one that cannot be accepted.
    data:
      type: object
      additionalProperties: false
      required: [documents, message]
      properties:
        documents: {type: array, maxItems: 20, items: {type: string, maxLength: 255}}
        message: {type: string, maxLength: 4000}
---
Read the applicant's current documents with your tool, because the applicant may have uploaded new ones since the application was read. The policy requires the certificate of incorporation, a registry extract or ownership chart that shows every owner of 25 percent or more, a government identity document for each of those owners and for one director, and a proof of the business address issued in the last three months.

Check that each document is readable, belongs to this business or person, is not expired, and agrees with the application. Report missing with the documents that are absent or cannot be accepted, and a message to the applicant that says, for each one, what to upload and why the current one was not accepted.
