# Запретить двойную бронь на уровне PostgreSQL

S14-T43-E02 · Стартовый проект

[Урок](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/b31d2125-7a4c-4e12-a724-da0b84abad13) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-43-exercise-02-prevent-overlaps) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-43-exercise-02-prevent-overlaps)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go test -tags integration -race ./...`

Стартер может не пройти часть тестов до исправления. Точный контракт и входные данные смотри в уроке.

[Краткое условие и ограничения](TASK.ru.md)
