# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 31`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 29 | 0.2.0 |  | question | **State the README's scale and horizon: how many programs and how many years the package is built for.** | 1 | 1 | 1 | 1 | 1 | 3 by 2 | 4.8 |
| 28 | 0.2.0 |  |  | **Fail the gate on a use of a deprecated API, by adding staticcheck to the test image and the compose command.** | 3 | 1 | 1 | 3 | 3 | 2 by 3, code health by 2 | 7.9 |
| 30 | 0.2.0 |  |  | **Move the release workflow's semver gate into a Python script with tests, so the check that guards a release is itself tested.** | 3 | 1 | 1 | 3 | 2 | code health by 2 | 4.4 |
| 27 | 0.2.1 |  |  | **Point the comment at `otlp_logs.go:22` to the real test, `TestFailingCollectorNeverBlocksTheProgram`.** | 1 | 1 | 1 | 1 | 1 | code health by 2 | 5.2 |

## Details

### 29. State the README's scale and horizon: how many programs and how many years the package is built for.

Found by the architecture pass of the release review of 0.2.0 (`README.md:9`). The goals name no scale or horizon, so a reviewer can't judge whether a design fits them. The human answers, and the answer goes under `## Goals` in the README. Question: how many programs will use this package, and for how many years must its code stay maintainable?

Touches:
- `README.md`: `## Goals` (small)

### 28. Fail the gate on a use of a deprecated API, by adding staticcheck to the test image and the compose command.

Found by the architecture pass of the release review of 0.2.0 (`compose.yml:15`). The gate runs gofmt, `go vet` and `go test -race`, so a deprecated OpenTelemetry API is found only when an upgrade fails to compile. staticcheck's SA1019 reports it earlier. Pin staticcheck to a full version in the image, and name it in the README's gate description.

Touches:
- `Dockerfile`
- `compose.yml`
- `README.md`: `## Development & testing`

### 30. Move the release workflow's semver gate into a Python script with tests, so the check that guards a release is itself tested.

Found by the principles pass of the release review of 0.2.0 (`.github/workflows/release.yml:50-108`). The release job has three steps, with four checks that no test runs, and `technical-principles.md` prefers a standalone, tested Python script. The checks: computing the next tag from the latest one and the bump, requiring the changelog heading for the new version, refusing a `**Breaking:**` entry under that heading in a patch release or in a minor release from v1.0.0, and requiring a `/vN` module path from v2. Move the four into a script in `release-tooling/`, with tests that cover a first tag, each bump, a missing heading, a `**Breaking:**` entry under each bump before and after v1.0.0 (including an indented one and one written `**Breaking**:`, which the grep at `release.yml:92` misses), and a module path with and without the suffix. Call the script from the workflow, and run its tests in the gate too, so a change to the script fails the gate, and name them in the README's gate description.

Touches:
- `.github/workflows/release.yml`: lines 50-108
- `release-tooling/`
- `compose.yml`
- `run-tests.sh`
- `Dockerfile`
- `README.md`: `## Development & testing` (small)

### 27. Point the comment at `otlp_logs.go:22` to the real test, `TestFailingCollectorNeverBlocksTheProgram`.

The comment cites `TestSilentCollectorNeverBlocksTheProgram`, which doesn't exist. The test that holds the guarantee is `TestFailingCollectorNeverBlocksTheProgram` in `otlp_blocking_test.go`. Found by a reviewer during item 26. A reader who follows the comment to the test doesn't find it. Filed for 0.2.1 at the human's request.

Touches:
- `otlp_logs.go`: lines 22-22
