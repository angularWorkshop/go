# Передать параметры и правильно закрыть Rows

**S14-T41-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/999eba6d-4e04-479a-9b52-2d64b291a333) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-41-exercise-02-queries-and-rows) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-41-exercise-02-queries-and-rows) · [English](README.md)

## Что здесь нужно сделать

Меняйте только lesson.go. Подробная теория в theory.md. Нужен предоставленный EDUTEC_TEST_DSN только отдельной временной базы. Не используйте production.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `review_test.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- SQL-инъекция через имя не меняет запрос
- Rows закрывается
- Ошибка во время чтения не превращается в короткий успешный список

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-41-exercise-02-queries-and-rows --single-branch https://github.com/angularWorkshop/go.git answer-topic-41-exercise-02-queries-and-rows
cd answer-topic-41-exercise-02-queries-and-rows
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
