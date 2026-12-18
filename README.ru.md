# Не дать пользователю изменить чужую бронь

S15-T47-E01 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/77c889d7-f160-424e-9973-fd20be72a241) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-47-exercise-01-ownership-and-roles) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-47-exercise-01-ownership-and-roles)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
