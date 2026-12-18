# Preventing double booking in PostgreSQL

Edit only constraints.sql. Read theory.en.md. EDUTEC_TEST_DSN must address the supplied disposable database, never production.

```sh
go test -race -tags integration -count=1 ./...
go vet -tags integration ./...
```
