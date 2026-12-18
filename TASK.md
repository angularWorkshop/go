# Replacing memory with PostgreSQL without changing the API

Edit only lesson.go. Read theory.en.md. EDUTEC_TEST_DSN must address the supplied disposable database, never production.

```sh
go test -race -tags integration -count=1 ./...
go vet -tags integration ./...
```
