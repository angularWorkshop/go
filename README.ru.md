# Практикум: подтвердить гарантии двумя соединениями

**S14-T44-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/40c8e86e-34f5-43c1-9be1-eceb36a0b7a8) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-44-exercise-02-db-concurrency-workshop) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-44-exercise-02-db-concurrency-workshop) · [English](README.md)

## Что здесь нужно сделать

Меняйте только regression_test.go. Нужна только отдельная временная PostgreSQL EDUTEC_TEST_DSN.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `regression_test.go`.
- Файлы для чтения и проверки: `fixture_test.go`, `go.mod`, `quality_test.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `regression_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Используется настоящая PostgreSQL и разные соединения
- После каждого сценария проверено состояние таблиц
- Тесты не зависят от Sleep и чужих тестовых данных

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-44-exercise-02-db-concurrency-workshop --single-branch https://github.com/angularWorkshop/go.git answer-topic-44-exercise-02-db-concurrency-workshop
cd answer-topic-44-exercise-02-db-concurrency-workshop
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
