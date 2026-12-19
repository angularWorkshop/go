# Одноразово обменять refresh-токен

**S15-T48-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/9879fb84-70b5-44ff-bf46-bd4f3f10bf6f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-01-atomic-refresh) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-01-atomic-refresh) · [English](README.md)

## Что здесь нужно сделать

Задание про атомарность хранения, а не про формат токена. Пометка родителя и появление заменяющей записи должны наблюдаться как одна операция.

## Карта проекта

- Реализация в эталоне: `rotate.go`.
- Файлы для чтения и проверки: `database_test.go`, `deadline_test.go`, `go.mod`, `postgres_atomicity_test.go`, `rotate_test.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Решение выполняет чтение, проверку состояния, отметку родителя и создание потомка внутри `store.Run`. Это сохраняет согласованное состояние даже при ошибке SQL.

## Что сверить в результате

- Успешный обмен оставляет ровно одного активного потомка.
- Ошибка при создании потомка не должна оставить родителя использованным.
- Повтор известной использованной записи возвращает предусмотренный отказ и отзывает её семейство.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-48-exercise-01-atomic-refresh --single-branch https://github.com/angularWorkshop/go.git answer-topic-48-exercise-01-atomic-refresh
cd answer-topic-48-exercise-01-atomic-refresh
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
