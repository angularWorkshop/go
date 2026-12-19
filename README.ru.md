# Создать opaque refresh-токен и защищённую cookie

**S15-T46-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/23e26fec-dc4f-4143-af38-9b93a115376a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-46-exercise-01-session-storage) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-46-exercise-01-session-storage) · [English](README.md)

## Что здесь нужно сделать

Токен, отправляемый клиенту, и запись в базе живут по разным правилам. Секрет возвращается только после успешной записи, а cookie получает ограничения на передачу.

## Карта проекта

- Реализация в эталоне: `session.go`.
- Файлы для чтения и проверки: `database_test.go`, `family_test.go`, `go.mod`, `schema.sql`, `session_test.go`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Решение хранит digest, завершает сохранение семейства и лишь затем отдаёт сырой токен клиенту. `CurrentSession` дополнительно проверяет активность семейства.

## Что сверить в результате

- Проверь `HttpOnly`, `Secure`, `SameSite` и путь `/api/v1/auth`.
- Ошибка `SaveFamily` не должна возвращать токен или оставлять работающую сессию.
- Используй переданные часы и проверь, что неактивное семейство не даёт доступ.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-46-exercise-01-session-storage --single-branch https://github.com/angularWorkshop/go.git answer-topic-46-exercise-01-session-storage
cd answer-topic-46-exercise-01-session-storage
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
