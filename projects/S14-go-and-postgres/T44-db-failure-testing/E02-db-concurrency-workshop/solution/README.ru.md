# Практикум: подтвердить гарантии двумя соединениями

Меняйте только regression_test.go. Прочитайте theory.md. Нужна только отдельная временная PostgreSQL EDUTEC_TEST_DSN.

```sh
go test -race -tags integration -count=1 ./...
```
