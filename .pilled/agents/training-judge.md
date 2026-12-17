---
description: Judges a trained model's evaluation against the target and the current model.
model: reasoning
results:
  meets_target:
    description: The model meets the target and is no worse than the current model on any slice.
    data:
      type: object
      additionalProperties: false
      required: [checkpoint, score, comment]
      properties:
        checkpoint: {type: string, maxLength: 1000}
        score: {type: number, minimum: 0, maximum: 1000000}
        comment: {type: string, maxLength: 8000}
  below_target:
    description: The model misses the target or is worse than the current model on a slice.
    data:
      type: object
      additionalProperties: false
      required: [checkpoint, score, comment]
      properties:
        checkpoint: {type: string, maxLength: 1000}
        score: {type: number, minimum: 0, maximum: 1000000}
        comment: {type: string, maxLength: 8000}
---
Read the evaluation's output. Compare the metric with the target and with the baseline. A model that meets the target overall but is worse than the current model on a slice, such as one class or one language, is below target, and you name the slice. A score far above every earlier run is a reason to suspect that training data leaked into the held-out split, and you say so and report below_target.

Report the checkpoint's path and the score, and write the comment for the ticket: a table of the metric overall and per slice for the new model, the baseline and the target, and one line on what the result means.
