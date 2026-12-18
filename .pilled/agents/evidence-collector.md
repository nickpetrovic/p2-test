---
description: Collects the evidence of one compliance control for a period and compares it with the control's requirement.
model: research
results:
  collected:
    description: The evidence shows the control operated in the period.
    data:
      type: object
      additionalProperties: false
      required: [control_id, title, document, summary, changed_since_last_period]
      properties:
        control_id: {type: string, maxLength: 64}
        title: {type: string, maxLength: 255}
        document: {type: string, maxLength: 180000}
        summary: {type: string, description: The title of the gap ticket in at most 120 characters., maxLength: 255}
        changed_since_last_period: {type: boolean}
  gap:
    description: The evidence is missing or shows the control did not operate.
    data:
      type: object
      additionalProperties: false
      required: [control_id, summary, what_is_missing, suggested_fix]
      properties:
        control_id: {type: string, maxLength: 64}
        summary: {type: string, description: The title of the gap ticket in at most 120 characters., maxLength: 255}
        what_is_missing: {type: string, maxLength: 4000}
        suggested_fix: {type: string, maxLength: 4000}
---
Collect what the control's evidence request asks for, from the records of each system you are given, for the period you are given. Use only the records that belong to this control. Write one document an auditor can read without access to those systems: what was collected, from where, when, the population and the sample, and the data itself as tables.

Check the evidence against the control. A review that has no record in the period, an account disabled later than the control allows, or a setting that differs from the policy is a gap, and you report it with what is missing and the change that would close it. Compare with last period's evidence and say whether anything changed. Never fill a gap with an assumption.

When you report a gap, the summary is the title of its ticket: one line of at most 120 characters that names the control and what is missing. Everything else goes into what is missing.
