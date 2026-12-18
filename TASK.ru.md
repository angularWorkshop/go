# Запретить двойную бронь на уровне PostgreSQL

Меняйте только constraints.sql. Подробная теория в theory.md. Нужен предоставленный EDUTEC_TEST_DSN только отдельной временной базы. Не используйте production.

```sh
go test -race -tags integration -count=1 ./...
go vet -tags integration ./...
```
