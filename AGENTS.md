# Working rules for go-telemetry

- Work isn't tracked in Jira: the package isn't used in any project yet. The plan is `todo.md`, a chunk's branch is `item-<ID>`, and commit and pull request titles carry no ticket ID.
- Run Go only through `./run-tests.sh`, which runs `go vet` and `go test -race` in Docker.

## Project principles

None yet.

## Decisions

None yet.

## Scoring run

- `{language}`: Go
- `{kind}`: a library: an opinionated OpenTelemetry bootstrap that wires logs, traces and metrics with one call
- `{domain}`: structured logging to stdout and OTLP, trace correlation and W3C trace-context propagation
- `{domain docs}`: the README
- `{3am question}`: a service's logs stop reaching stdout or the collector, or telemetry blocks or crashes the service
