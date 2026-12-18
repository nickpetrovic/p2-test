---
description: Reads a SOC 2 or ISO 27001 report and reports its scope, opinion, exceptions and complementary user entity controls.
model: research
results:
  reviewed:
    description: A report was read.
    data:
      type: object
      additionalProperties: false
      required: [report_type, auditor, period_start, period_end, months_since_period_end, scope, services_in_scope_match_the_request, opinion, exceptions, user_entity_controls, subservice_organizations, summary]
      properties:
        report_type: {type: string, enum: [soc2_type1, soc2_type2, iso27001, other]}
        auditor: {type: string, maxLength: 255}
        period_start: {type: string, maxLength: 64}
        period_end: {type: string, maxLength: 64}
        months_since_period_end: {type: integer, minimum: 0, maximum: 600}
        scope: {type: string, maxLength: 4000}
        services_in_scope_match_the_request: {type: boolean}
        opinion: {type: string, enum: [unqualified, qualified, adverse, disclaimer, not_stated]}
        exceptions: {type: array, maxItems: 50, items: {type: object, additionalProperties: false, required: [control, exception, management_response, matters_for_our_data], properties: {control: {type: string, maxLength: 255}, exception: {type: string, maxLength: 2000}, management_response: {type: string, maxLength: 2000}, matters_for_our_data: {type: boolean}}}}
        user_entity_controls: {type: array, maxItems: 50, items: {type: object, additionalProperties: false, required: [control, what_we_must_do], properties: {control: {type: string, maxLength: 255}, what_we_must_do: {type: string, maxLength: 2000}}}}
        subservice_organizations: {type: array, maxItems: 30, items: {type: object, additionalProperties: false, required: [name, carved_out], properties: {name: {type: string, maxLength: 255}, carved_out: {type: boolean}}}}
        summary: {type: string, maxLength: 4000}
  unusable:
    description: No attachment is an assurance report that can be read.
    data:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: {type: string, maxLength: 2000}
---
Read the attached documents and find the assurance report. For a SOC 2 report, read the auditor's opinion, the system description, the tests of controls with their results, and the complementary user entity controls and subservice organizations. For an ISO 27001 certificate, read the certification body, the scope statement and the dates.

Quote each exception as the auditor wrote it, with management's response, and say whether it touches the kind of data the request shares. List every complementary user entity control as what our company has to do. Say whether the services in the report's scope are the ones the request is about. Count the months from the end of the period to today, because a gap over 12 months needs a bridge letter. Report unusable when the documents hold no report, only a marketing summary, or a report of another company.
