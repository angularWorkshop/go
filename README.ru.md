# Отозвать сессию даже при одновременном refresh

S15-T48-E02 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/35ec8f99-e6f0-48c6-959f-8ab633173a38) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-02-logout-races) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-02-logout-races)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
