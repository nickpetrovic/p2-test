# p2-test

A test repository for pilled. It holds a small Go service, `tally`, and the pilled configuration of the workspace that uses it.

## The service

`tally` counts votes for a fixed list of options.

- `POST /votes/{option}` adds one vote and answers 204, or 404 for an option the poll does not have.
- `GET /results` answers the count of every option as JSON.
- `GET /leaderboard?limit=N` answers the N options with the most votes, most first.

Run it with `go run .` and test it with `go test -race ./...`. It listens on `127.0.0.1:8080`, or on the address in `TALLY_ADDRESS`.

## The pilled configuration

- `.pilled/pills/ticket-implementation.yaml` is a pill that implements a ticket, opens its pull request and sees it through review.
- `.pilled/agents/implementer.md` is the agent that pill runs.

The `code-review` pill and its reviewer are the ones pilled ships.
