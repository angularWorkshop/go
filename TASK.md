# Bounding a resource and initializing once

Bound concurrent upstream calls and perform one finite initialization, preserving its cached error.

Read theory.en.md. Edit only lesson.go. Other source, tests, and the module are supplied.

```sh
gofmt -w lesson.go
go test -race -count=1 ./...
go vet ./...
```

Native Go with CGO and a C compiler is required. Local verification does not establish a published browser runner. An ordinary successful run is not a race-detector substitute.
