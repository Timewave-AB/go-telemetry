# Changelog

## Unreleased
- Fix a data race in the stdout log handler: lines from goroutines logging at once no longer interleave, and a record no longer prints another goroutine's group prefix.
