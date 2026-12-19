---
description: Reads three files of its checkout one after the other, so its task makes several model requests under a model limit of one cent.
model: reasoning
checkout: read
limits: {cost: 0.01}
results:
  read:
    description: The three files were read.
    data:
      type: object
      additionalProperties: false
      required: [module]
      properties:
        module: {type: string, maxLength: 200}
---
Use the Read tool three times, one call per turn and never two in one turn: first `README.md`, then `go.mod`, then `main.go`. Then report the module path that `go.mod` declares as read. Do nothing else.
