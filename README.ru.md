# Заменить память на PostgreSQL, сохранив API

**S14-T42-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/fe0d379b-f194-4bbe-bea5-9fd9947d7f6d) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-42-exercise-02-postgres-repository) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-42-exercise-02-postgres-repository) · [English](README.md)

## Что здесь нужно сделать

Меняйте только lesson.go. Подробная теория в theory.md. Нужен предоставленный EDUTEC_TEST_DSN только отдельной временной базы. Не используйте production.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `process_test.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Одинаковые результаты и доменные ошибки у двух реализаций
- Нормализованные имена уникальны одинаково
- После перезапуска процесса данные сохранены

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-42-exercise-02-postgres-repository --single-branch https://github.com/angularWorkshop/go.git lesson-topic-42-exercise-02-postgres-repository
cd lesson-topic-42-exercise-02-postgres-repository
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
