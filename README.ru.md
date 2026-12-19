# Не превратить panic в успешный ответ

**S10-T29-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/586f3087-f755-48c5-9bb9-cd06e84b4ac4) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-29-exercise-02-panic-boundary) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-29-exercise-02-panic-boundary) · [English](README.md)

## Что здесь нужно сделать

Добавить recovery на границе запроса и исправить middleware, которое пишет 200 до вызова handler.

Меняйте только lesson.go. Остальные исходники и go.mod предоставлены.

Учебная нативная практика без публикации browser-runner. Не открывайте этот API без авторизации в интернете.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Panic до ответа даёт 500 без stack trace клиенту
- Обычная ошибка обрабатывается без panic
- Нет обещания откатить уже отправленное тело

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-29-exercise-02-panic-boundary --single-branch https://github.com/angularWorkshop/go.git lesson-topic-29-exercise-02-panic-boundary
cd lesson-topic-29-exercise-02-panic-boundary
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
