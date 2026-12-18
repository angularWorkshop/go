# Настроить запуск, readiness и корректную остановку

S18-T59-E01 · Эталонное решение

[Урок](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/d0b7e5ee-301c-42f8-9ad7-73c59b429bc5) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-59-exercise-01-final-operations) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-59-exercise-01-final-operations)

## Как запустить

Открой ветку локально и используй версию Go из `go.mod`.

Для интеграционных тестов задай `EDUTEC_TEST_DSN` на отдельную локальную PostgreSQL 17. Тесты могут менять схему и данные. Не используй базу приложения или реальные данные. В проекте есть учебная схема.

`go build ./...`

Для задания с выводом запускай `go run .` после исправления и сравни результат с ожидаемым в уроке.

Локальная команда выше покрывает только доступные проверки. Для Docker, профилирования и полного итогового сценария следуй условиям урока.

[Краткое условие и ограничения](TASK.ru.md)
