# Working rules for go-telemetry

- A Timewave service depends on this package, and public programs may too, so a breaking change reaches callers. `README.md` → "Audience" says which releases may hold one.
- Where the work comes from decides the branch name and the titles of commits and pull requests:
  - An item in the plan, `todo.md`: the branch is `item-<ID>`, and titles don't open with an ID.
  - A ticket in Timewave's Jira: the branch is the ticket's ID, such as `TW-13164`. The ID opens the pull request title and the title of each commit that makes the change, as in `TW-13164 - <what the change does>`. A title whose format a review tool reads, such as `Answer <pass> round <n>: …`, stays without the ID. The ticket needs no item in `todo.md`.
- Run Go only in the Docker test image, as `./run-tests.sh` does.
- Mutation-test a branch's changed Go lines with Gremlins and its changed Python lines with mutmut, both of which the test image holds. `--prefix` runs each tool in that image and mounts the repository's `.git` folder, which a worktree keeps outside its own folder:

  ```sh
  ~/.claude/bin/run-heavy ~/.claude/bin/mutate-changes --prefix 'common="$(git rev-parse --path-format=absolute --git-common-dir)"; docker compose run --rm -v "$PWD:$PWD" -v "$common:$common" -w "$PWD" $(printenv | sed -n "s/^\(GIT_CONFIG_[A-Z0-9_]*\)=.*/-e \1/p") test sh -c '\''git config --global --add safe.directory "*" && exec "$@"'\'' sh'
  ```

## Finding your way

Read a part, not a whole file:

- `README.md`: list its sections with `grep -n '^##' README.md`, then read the one you need.
- The Go files in the root: find a function, type or test with `grep -n '<its name>' *.go`, then read around the line it prints.
- `run-tests.sh` and `compose.yml`: running the tests doesn't need either read.

## Project principles

None yet.

## Decisions

- Install Options.OnError itself as the OTel error handler, and guard only write errors against recursion
- Keep levelProcessor, so Level also gates records sent straight through OTel().LoggerProvider
- Keep every Go file in the one root package

## Scoring run

- `{language}`: Go
- `{kind}`: a library: an opinionated OpenTelemetry bootstrap that wires logs, traces and metrics with one call
- `{domain}`: structured logging to stdout and OTLP, trace correlation and W3C trace-context propagation
- `{domain docs}`: the README
- `{3am question}`: a service's logs stop reaching stdout or the collector, or telemetry blocks or crashes the service
