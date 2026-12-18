# Moving business rules out of HTTP handlers

Separate transport, application service and repository without changing the room API.

Read theory.en.md. Edit only lesson.go. Other source files and go.mod are supplied.

```sh
gofmt -w lesson.go
go test -count=1 ./...
go vet ./...
```

Native educational practice without a published browser runner. Do not expose this unauthenticated API to the internet.
