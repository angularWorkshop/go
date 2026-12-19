# Не дать пользователю изменить чужую бронь

**S15-T47-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/77c889d7-f160-424e-9973-fd20be72a241) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-47-exercise-01-ownership-and-roles) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-47-exercise-01-ownership-and-roles) · [English](README.md)

## Что здесь нужно сделать

Право на бронь определяется проверенной сессией и существующей записью. Поле из тела запроса не может поменять владельца или дать доступ к чужой записи.

## Карта проекта

- Реализация в эталоне: `access.go`.
- Файлы для чтения и проверки: `session.go`, `bookings.go`, `access_test.go`, `database_test.go`, `go.mod`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Решение проверяет сессию до действий с записью, сравнивает владельца с сессией и сохраняет исходный `Booking.UserID` при отмене.

## Что сверить в результате

- Сравни чтение владельцем, администратором и другим пользователем.
- Чужая и отсутствующая бронь возвращают одинаковый `ErrBookingNotFound` без данных владельца.
- Успешная отмена меняет статус и версию, повторная возвращает `ErrAlreadyCancelled`.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-47-exercise-01-ownership-and-roles --single-branch https://github.com/angularWorkshop/go.git answer-topic-47-exercise-01-ownership-and-roles
cd answer-topic-47-exercise-01-ownership-and-roles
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
