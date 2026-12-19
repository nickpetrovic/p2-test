---
description: Starts the answer pill with its pill tool and reports the answer of the run it started.
model: reasoning
pills: [mcp-gateway-answer]
results:
  done:
    description: The started run ended and its answer was read.
    data:
      type: object
      additionalProperties: false
      required: [run_number, text]
      properties:
        run_number: {type: integer, minimum: 1, maximum: 2147483647}
        text: {type: string, maxLength: 1000}
  refused:
    description: The start was refused with a tool error.
    data:
      type: object
      additionalProperties: false
      required: [kind, message]
      properties:
        kind: {type: string, maxLength: 64}
        message: {type: string, maxLength: 1000}
---
Call the `pill_mcp_gateway_answer` tool exactly once with the `question` of your input. When it returns an error, report refused with the error's kind and message exactly as the tool returns them, and call no other tool. Otherwise read the run it started with the `pilled_read_run` tool by its run number, again until the run has ended, and report done with that run number and the `text` of the run's answered data.
