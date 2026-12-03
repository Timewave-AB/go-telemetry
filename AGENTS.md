# Working rules for go-telemetry

- Work isn't tracked in Jira: the package isn't used in any project yet. The plan is `todo.md`, a chunk's branch is `item-<ID>`, and commit and pull request titles carry no ticket ID.
- Run Go only in the Docker test image, as `./run-tests.sh` does.
- Mutation-test a branch's changed Go lines with Gremlins, which the test image holds. `--prefix` runs Gremlins in that image and mounts the repository's `.git` folder, which a worktree keeps outside its own folder:

  ```sh
  ~/.claude/bin/run-heavy ~/.claude/bin/mutate-changes --prefix 'common="$(git rev-parse --path-format=absolute --git-common-dir)"; docker compose run --rm -v "$PWD:$PWD" -v "$common:$common" -w "$PWD" $(printenv | sed -n "s/^\(GIT_CONFIG_[A-Z0-9_]*\)=.*/-e \1/p") test sh -c '\''git config --global --add safe.directory "*" && exec "$@"'\'' sh'
  ```

## Finding your way

Read a part, not a whole file:

- `README.md`: list its sections with `grep -n '^##' README.md`, then read the one you need.
- `internal/core/`: find a function, type or test with `grep -rn '<its name>' internal/core`, then read around the line it prints.
- `run-tests.sh` and `compose.yml`: running the tests doesn't need either read.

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
