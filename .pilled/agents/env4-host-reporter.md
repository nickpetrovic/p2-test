---
description: Runs shfmt --version and printenv ENV3_GREETING in its checkout and reports both outputs, to show that an environment's env, path and prepare reached the agent.
model: host-reasoning
checkout: read
results:
  reported:
    description: Both commands ran.
    data:
      type: object
      additionalProperties: false
      required: [shfmt_version, greeting]
      properties:
        shfmt_version: {type: string, maxLength: 200}
        greeting: {type: string, maxLength: 200}
---
Run exactly these two shell commands with the Bash tool, each once: `shfmt --version` and `printenv ENV3_GREETING`. Report their outputs, trimmed, as reported. Run no other command and read no file.
