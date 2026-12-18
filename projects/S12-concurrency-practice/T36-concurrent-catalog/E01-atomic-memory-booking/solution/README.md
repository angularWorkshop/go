# Checking and adding a booking atomically

Protect conflict checking and insertion as one memory operation, preserving UTC and half-open interval rules.

Read theory.en.md. Edit only lesson.go. Other source, trusted checks, and the module are supplied.

```sh
gofmt -w lesson.go
go test -race -count=1 ./...
go vet ./...
```

Native Go with CGO and a C compiler is required. Local verification does not establish a published browser runner. An ordinary successful run is not a race-detector substitute.
