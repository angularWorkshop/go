# Одноразово обменять refresh-токен

S15-T48-E01 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/9879fb84-70b5-44ff-bf46-bd4f3f10bf6f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-01-atomic-refresh) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-01-atomic-refresh)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
