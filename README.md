# p2-test

A test repository for pilled. It holds a small Go service, `tally`, and the pilled configuration of the workspace that uses it.

## The service

`tally` counts votes for a fixed list of options.

- `POST /votes/{option}` adds one vote and answers 204, or 404 for an option the poll does not have.
- `GET /results` answers the count of every option as JSON.

Run it with `go run .` and test it with `go test -race ./...`. It listens on `127.0.0.1:8080`, or on the address in `TALLY_ADDRESS`.

## The pilled configuration

- `.pilled/pills/` holds one pill per workflow, named `<department>-<workflow>`: `sdlc-ticket-to-merge` and `sdlc-code-review`, `security-vendor-review`, `security-questionnaire`, `security-access-request`, `security-phishing-report` and `security-vulnerability-patch`, `compliance-customer-onboarding`, `compliance-evidence-collection` and `compliance-sanctions-alert-review`, `legal-contract-review`, `finance-invoice-approval` and `ml-model-training`. The `phase-*` pills each try one feature of the pill format.
- `.pilled/agents/` holds the agents those pills run.
- `.pilled/steps/` holds the mock steps, one file per outside service that pilled has no integration for, such as `jira.yaml` and `modal.yaml`. Each step gives its results an example and names the result it answers by default.

`sdlc-code-review` has the steps of the `code-review` pill that pilled ships, and runs the reviewer pilled ships.
