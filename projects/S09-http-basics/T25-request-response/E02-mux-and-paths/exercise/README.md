# Routing methods and paths with ServeMux

Dispatch requests by method and path with ServeMux and validate path IDs.

Read theory.en.md. Edit only lesson.go; provided checks do not replace the environment’s trusted assessment.

```sh
gofmt -w lesson.go
go test -count=1 ./...
go vet ./...
```

This educational API has no authorization. Do not expose it to the internet. Checks are local; the native browser runner is not connected yet.
