# Отозвать сессию даже при одновременном refresh

**S15-T48-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/35ec8f99-e6f0-48c6-959f-8ab633173a38) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-02-logout-races) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-02-logout-races) · [English](README.md)

## Что здесь нужно сделать

Выход относится к одному семейству сессии. Он должен сохранить результат даже если в это же время идёт обмен refresh, и не должен завершать другие сессии пользователя.

## Карта проекта

- Реализация в эталоне: `revoke.go`.
- Файлы для чтения и проверки: `access_test.go`, `database_test.go`, `deadline_test.go`, `go.mod`, `postgres_atomicity_test.go`, `revoke_test.go`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Решение отзывает всё нужное семейство внутри `store.Run` и возвращает итог транзакции. Другие семейства остаются нетронутыми.

## Что сверить в результате

- После выхода в нужном семействе не остаётся активных потомков.
- Повторный выход по известной записи не меняет результат.
- В интеграционном сценарии прежний Bearer получает `401`, а другая сессия пользователя сохраняет доступ.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-48-exercise-02-logout-races --single-branch https://github.com/angularWorkshop/go.git answer-topic-48-exercise-02-logout-races
cd answer-topic-48-exercise-02-logout-races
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
