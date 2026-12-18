# Building a middleware chain and request IDs

Wrap a handler with request identification and duration recording.

Read theory.en.md. Edit only lesson.go. Other source files and go.mod are supplied.

```sh
gofmt -w lesson.go
go test -count=1 ./...
go vet ./...
```

Native educational practice without a published browser runner. Do not expose this unauthenticated API to the internet.
