FROM golang:1.27-alpine

# gcc + musl-dev are needed for -race (CGO). Gremlins' --diff mode reads git.
RUN apk --no-cache add gcc git musl-dev

# Gremlins mutation-tests changed lines. Renovate doesn't track this pin.
RUN go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.7.0 \
    && go clean -cache -modcache

WORKDIR /src

ENV CGO_ENABLED=1 \
    GOCACHE=/go-cache/build \
    GOMODCACHE=/go-cache/mod
