# Проверить access JWT и действительность сессии

S15-T46-E02 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/dcd9ec36-bae2-4897-8917-5b58034bebec) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-46-exercise-02-jwt-validation) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-46-exercise-02-jwt-validation)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
