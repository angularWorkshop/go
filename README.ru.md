# Применить миграции один раз и заметить повреждение

**S14-T42-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/0768a6f7-f0d5-4dca-869b-1e32064e2608) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-42-exercise-01-migration-runner) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-42-exercise-01-migration-runner) · [English](README.md)

## Что здесь нужно сделать

Меняйте только lesson.go. Подробная теория в theory.md. Нужен предоставленный EDUTEC_TEST_DSN только отдельной временной базы. Не используйте production.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Повторный запуск не меняет схему
- Несовпавший checksum останавливает работу
- Два запуска не применяют миграцию дважды

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-42-exercise-01-migration-runner --single-branch https://github.com/angularWorkshop/go.git answer-topic-42-exercise-01-migration-runner
cd answer-topic-42-exercise-01-migration-runner
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
