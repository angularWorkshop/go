# Запретить двойную бронь на уровне PostgreSQL

**S14-T43-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/b31d2125-7a4c-4e12-a724-da0b84abad13) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-43-exercise-02-prevent-overlaps) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-43-exercise-02-prevent-overlaps) · [English](README.md)

## Что здесь нужно сделать

Меняйте только constraints.sql. Подробная теория в theory.md. Нужен предоставленный EDUTEC_TEST_DSN только отдельной временной базы. Не используйте production.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `constraints.sql`.
- Файлы для чтения и проверки: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `constraints.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Два конкурентных конфликтующих INSERT не проходят оба
- Соседние интервалы разрешены
- Отменённая бронь не блокирует слот

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-43-exercise-02-prevent-overlaps --single-branch https://github.com/angularWorkshop/go.git answer-topic-43-exercise-02-prevent-overlaps
cd answer-topic-43-exercise-02-prevent-overlaps
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
