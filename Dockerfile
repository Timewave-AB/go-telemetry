FROM golang:1.27-alpine

# gcc + musl-dev are needed for -race (CGO). Gremlins' --diff mode reads git.
# python3 runs the tests of release-tooling/.
RUN apk --no-cache add gcc git musl-dev python3

# Gremlins mutation-tests changed lines, and staticcheck lints. Bump both
# versions here by hand: Renovate doesn't read a go install line.
RUN go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.7.0 \
    && go install honnef.co/go/tools/cmd/staticcheck@v0.8.2 \
    && go clean -cache -modcache

WORKDIR /src

ENV CGO_ENABLED=1 \
    GOCACHE=/go-cache/build \
    GOMODCACHE=/go-cache/mod
