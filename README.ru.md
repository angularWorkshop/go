# Развести CORS, CSRF и ограничение запросов

**S15-T47-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/883dd991-7f71-4f84-934c-e176f335aa8e) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-47-exercise-02-csrf-cors-limits) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-47-exercise-02-csrf-cors-limits) · [English](README.md)

## Что здесь нужно сделать

У трёх функций разные задачи: CORS описывает разрешённые источники, CSRF проверяет связанный с сессией запрос, а лимитер удерживает частоту запросов в заданных пределах.

## Карта проекта

- Реализация в эталоне: `protection.go`.
- Файлы для чтения и проверки: `browser.go`, `database_test.go`, `go.mod`, `protection_test.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Эталон разделяет проверки, не использует `*` с credentials и пополняет лимит только через время, переданное в `Allow`.

## Что сверить в результате

- Разрешённый origin возвращается точно; неизвестный не получает разрешающих заголовков.
- Пустое или несовпадающее значение CSRF не пропускается.
- Проверь исчерпание ведра и восстановление по переданному времени без ожиданий и реальных часов.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-47-exercise-02-csrf-cors-limits --single-branch https://github.com/angularWorkshop/go.git answer-topic-47-exercise-02-csrf-cors-limits
cd answer-topic-47-exercise-02-csrf-cors-limits
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

[Исходное условие](TASK.ru.md)
