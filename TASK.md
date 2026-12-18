# Keeping panic separate from successful responses

Recover at a request boundary without inventing a rollback of committed responses.

Read theory.en.md. Edit only lesson.go. Other source files and go.mod are supplied.

```sh
gofmt -w lesson.go
go test -count=1 ./...
go vet ./...
```

Native educational practice without a published browser runner. Do not expose this unauthenticated API to the internet.
