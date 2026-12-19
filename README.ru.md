# Передать отмену через context.Context

**S11-T33-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fbd8c55e-25bc-46bd-8619-b2afbb65ffd0/exercise/d3f81e6d-26dd-4b7d-9db7-f99b78188cd8) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-33-exercise-01-context-deadline) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-33-exercise-01-context-deadline) · [English](README.md)

## Что здесь нужно сделать

Добавить контекст в сервис и HTTP-клиент через NewRequestWithContext.

Меняйте только lesson.go. Остальные исходники, тесты и модуль предоставлены.

Нужен native Go с CGO и C-компилятором. Локальная проверка не означает публикацию browser-runner. Не заменяйте реальный race detector обычным успешным запуском.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Отмена прерывает ожидание
- Причина ошибки различима
- request.Context передан дальше вместо context.Background

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-33-exercise-01-context-deadline --single-branch https://github.com/angularWorkshop/go.git answer-topic-33-exercise-01-context-deadline
cd answer-topic-33-exercise-01-context-deadline
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
