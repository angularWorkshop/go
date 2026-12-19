# Вынести правила из HTTP-обработчика

**S10-T28-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/1087b586-8fe1-4c21-b681-fc7e66ccb9fc) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-28-exercise-01-api-boundaries) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-28-exercise-01-api-boundaries) · [English](README.md)

## Что здесь нужно сделать

Рефакторить CRUD на handler, service и memory repository без изменения HTTP-контракта.

Меняйте только lesson.go. Остальные исходники и go.mod предоставлены.

Учебная нативная практика без публикации browser-runner. Не открывайте этот API без авторизации в интернете.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Старые HTTP-тесты остаются зелёными
- Правила нормализации не дублируются
- Сервис тестируется без HTTP

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-28-exercise-01-api-boundaries --single-branch https://github.com/angularWorkshop/go.git lesson-topic-28-exercise-01-api-boundaries
cd lesson-topic-28-exercise-01-api-boundaries
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
