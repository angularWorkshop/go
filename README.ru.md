# Собрать цепочку middleware и request ID

**S10-T29-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/6418b708-4e67-4de1-89a8-cdd5820f65e6) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-29-exercise-01-middleware-chain) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-29-exercise-01-middleware-chain) · [English](README.md)

## Что здесь нужно сделать

Добавить middleware идентификатора запроса и измерения длительности через подготовленную функцию записи результата.

Меняйте только lesson.go. Остальные исходники и go.mod предоставлены.

Учебная нативная практика без публикации browser-runner. Не открывайте этот API без авторизации в интернете.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- В ответе есть валидированный request ID
- Handler не вызывается дважды
- Недопустимый внешний ID заменён, а не отражён как есть

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-29-exercise-01-middleware-chain --single-branch https://github.com/angularWorkshop/go.git answer-topic-29-exercise-01-middleware-chain
cd answer-topic-29-exercise-01-middleware-chain
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
