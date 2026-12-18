# Заменить память на PostgreSQL, сохранив API

S14-T42-E02 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/fe0d379b-f194-4bbe-bea5-9fd9947d7f6d) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-42-exercise-02-postgres-repository) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-42-exercise-02-postgres-repository)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
