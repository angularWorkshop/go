# Вынести правила из HTTP-обработчика

Рефакторить CRUD на handler, service и memory repository без изменения HTTP-контракта.

Прочитайте theory.md. Меняйте только lesson.go. Остальные исходники и go.mod предоставлены.

```sh
gofmt -w lesson.go
go test -count=1 ./...
go vet ./...
```

Учебная нативная практика без публикации browser-runner. Не открывайте этот API без авторизации в интернете.
