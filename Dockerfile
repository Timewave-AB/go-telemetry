FROM golang:1.27-alpine

# gcc + musl-dev are needed for -race (CGO). Gremlins' --diff mode reads git.
# python3 runs the tests of release-tooling/ in the gate. mutmut, which runs them through pytest,
# mutation-tests the Python lines a branch changes. Bump both pins by hand, like the versions below.
RUN apk --no-cache add gcc git musl-dev py3-pip python3 \
    && pip install --no-cache-dir --break-system-packages mutmut==3.10.0 pytest==9.2.0

# Gremlins mutation-tests changed lines, and staticcheck lints. Bump both
# versions here by hand: Renovate doesn't read a go install line.
RUN go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.1 \
    && go install honnef.co/go/tools/cmd/staticcheck@v0.8.2 \
    && go clean -cache -modcache

WORKDIR /src

ENV CGO_ENABLED=1 \
    GOCACHE=/go-cache/build \
    GOMODCACHE=/go-cache/mod
