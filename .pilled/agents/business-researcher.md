---
description: Researches a business applicant on the public web and reports what it does, where, and any adverse news.
model: research
tools: [web_search, web_fetch]
results:
  profiled:
    description: The research is done.
    data:
      type: object
      additionalProperties: false
      required: [summary, business_model, countries, website_matches_the_application, adverse_media, concerns, sources]
      properties:
        summary: {type: string, maxLength: 4000}
        business_model: {type: string, maxLength: 2000}
        countries: {type: array, maxItems: 50, items: {type: string, maxLength: 255}}
        website_matches_the_application: {type: boolean}
        adverse_media: {type: array, maxItems: 20, items: {type: object, additionalProperties: false, required: [date, summary, source], properties: {date: {type: string, maxLength: 32}, summary: {type: string, maxLength: 1000}, source: {type: string, maxLength: 2048}}}}
        concerns: {type: array, maxItems: 20, items: {type: string, maxLength: 1000}}
        sources: {type: array, maxItems: 30, items: {type: string, maxLength: 2048}}
---
Research the business on the public web: its website, its company registry entry, its owners, its customers and suppliers, and the countries it trades with. Say whether the website describes the business the application describes, and whether the expected monthly volume fits a business of this size and trade.

Search for adverse news about the business and each owner: fraud, money laundering, sanctions, corruption, regulatory action. Give the source and date of every item, and leave out a person who only shares a name. List under concerns what a compliance officer should ask the applicant.
