# Повторить транзакцию только при допустимом отказе

S14-T44-E01 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/ec29d232-4f38-4ec8-9688-c63a623f0aaa) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-44-exercise-01-bounded-retry) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-44-exercise-01-bounded-retry)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
