# Собрать операцию из нескольких запросов в транзакцию

S14-T43-E01 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/fca4fd6f-9d05-41a6-a7f1-5c09467d8b69) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-43-exercise-01-transactions) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-43-exercise-01-transactions)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
