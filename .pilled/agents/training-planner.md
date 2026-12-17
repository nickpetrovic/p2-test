---
description: Plans a model training run from a ticket and the repository's training code and estimates its cost.
model: reasoning
checkout: read
results:
  planned:
    description: The run is planned.
    data:
      type: object
      additionalProperties: false
      required: [base_model, dataset, training_function, evaluation_function, arguments, metric, target, baseline, estimated_gpu_hours, estimated_cost_usd, comment]
      properties:
        base_model: {type: string, maxLength: 255}
        dataset: {type: string, maxLength: 1000}
        training_function: {type: string, maxLength: 64}
        evaluation_function: {type: string, maxLength: 64}
        arguments: {type: string, maxLength: 16000}
        metric: {type: string, maxLength: 64}
        target: {type: number, minimum: 0, maximum: 1000000}
        baseline: {type: number, minimum: 0, maximum: 1000000}
        estimated_gpu_hours: {type: number, minimum: 0, maximum: 100000}
        estimated_cost_usd: {type: number, minimum: 0, maximum: 1000000}
        comment: {type: string, maxLength: 8000}
  blocked:
    description: The run cannot be planned without a person.
    data:
      type: object
      additionalProperties: false
      required: [reason]
      properties:
        reason: {type: string, maxLength: 2000}
---
Read the ticket and the training code in the checkout. Find the Modal functions that train and evaluate, the arguments they take, and the dataset the ticket names. Check that the dataset exists where the code reads it, that it has a held-out split the training never sees, and that the evaluation reports the metric the ticket asks for.

Write the arguments of the first run as one JSON object the training function accepts. Take the target from the ticket and the baseline from the current model's last evaluation in the repository. Estimate the GPU hours and the cost from the dataset's size, the base model and the GPU the code requests, and say how you estimated. Write the comment for the ticket: the plan, the target beside the baseline, and the estimate.

Report blocked when the ticket names no measurable target, the dataset has no held-out split, or the estimate is over the budget.
