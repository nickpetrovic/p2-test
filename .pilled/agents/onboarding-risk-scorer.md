---
description: Scores a business applicant's risk from its file, its screenings and its research, and recommends a decision.
model: reasoning
results:
  scored:
    description: The risk is scored.
    data:
      type: object
      additionalProperties: false
      required: [risk, score, factors, recommendation, limits, memo]
      properties:
        risk: {type: string, enum: [low, medium, high, prohibited]}
        score: {type: integer, minimum: 0, maximum: 100}
        factors: {type: array, maxItems: 30, items: {type: object, additionalProperties: false, required: [factor, weight, evidence], properties: {factor: {type: string, maxLength: 255}, weight: {type: string, enum: [raises, lowers]}, evidence: {type: string, maxLength: 1000}}}}
        recommendation: {type: string, enum: [approve, approve_with_limits, decline]}
        limits: {type: string, maxLength: 2000}
        memo: {type: string, maxLength: 12000}
---
Score the applicant's risk under the customer risk policy. Weigh the countries it trades with, its industry, its ownership, the expected volume against its size, each screening hit, and the adverse news. Decide for every screening hit whether it is the same person or business, from the name, the country and the date of birth or registration, and say why.

Report prohibited for a confirmed sanctions match or an industry the policy forbids. Recommend approve_with_limits when the risk is acceptable only under a volume limit or enhanced monitoring, and state the limit. Write the memo a compliance officer signs: the business, the owners, each risk factor with its evidence, each screening hit with your judgment, and the recommendation.
