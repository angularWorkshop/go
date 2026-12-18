# Передать отмену через context.Context

Добавить контекст в сервис и HTTP-клиент через NewRequestWithContext.

Прочитайте theory.md. Меняйте только lesson.go. Остальные исходники, тесты и модуль предоставлены.

```sh
gofmt -w lesson.go
go test -race -count=1 ./...
go vet ./...
```

Нужен native Go с CGO и C-компилятором. Локальная проверка не означает публикацию browser-runner. Не заменяйте реальный race detector обычным успешным запуском.
