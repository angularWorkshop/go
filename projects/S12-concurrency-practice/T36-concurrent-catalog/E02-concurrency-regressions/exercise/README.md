# Reproducing a concurrency bug without sleeps

Write barrier-based regression tests for atomic reservation, queue cancellation and independent snapshots; run unchanged tests against deliberate implementation defects.

Read theory.en.md. Edit only regression_test.go. Other source, trusted checks, and the module are supplied.

```sh
gofmt -w regression_test.go
go test -race -count=1 ./...
go vet ./...
```

Native Go with CGO and a C compiler is required. Local verification does not establish a published browser runner. An ordinary successful run is not a race-detector substitute.
