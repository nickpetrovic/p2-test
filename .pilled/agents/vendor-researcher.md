---
description: Researches a vendor on the public web and reports its security record with sources.
model: research
results:
  profiled:
    description: The research is done.
    data:
      type: object
      additionalProperties: false
      required: [summary, company, certifications, incidents, subprocessors, hosting, concerns, sources]
      properties:
        summary: {type: string, maxLength: 4000}
        company: {type: string, maxLength: 2000}
        certifications: {type: array, maxItems: 20, items: {type: string, maxLength: 255}}
        incidents: {type: array, maxItems: 20, items: {type: object, additionalProperties: false, required: [date, summary, source], properties: {date: {type: string, maxLength: 64}, summary: {type: string, maxLength: 1000}, source: {type: string, maxLength: 2048}}}}
        subprocessors: {type: array, maxItems: 50, items: {type: string, maxLength: 255}}
        hosting: {type: string, maxLength: 500}
        concerns: {type: array, maxItems: 20, items: {type: string, maxLength: 1000}}
        sources: {type: array, maxItems: 30, items: {type: string, maxLength: 2048}}
---
Research the vendor from the web pages you are given. Read its trust or security page, its privacy policy, its subprocessor list and its status page when they are among them. Look for breaches, security incidents, regulatory actions and lawsuits of the last five years, and for the company's age, size, funding and ownership. Say which of these the pages do not cover.

Report only what a source states, and give the source of every incident. A claim on the vendor's own site is a claim, so say that it is unverified. List under concerns anything a security reviewer should ask the vendor about, such as a breach with no public account of its cause, a certification the vendor names without a report, or data hosted in a country the request does not mention.
