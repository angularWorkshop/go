# Сделать запрос и обработать ответ другого сервиса

**S10-T30-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/fd512387-f0b3-48d1-924e-0f9f2ab58e6f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-30-exercise-01-client-response) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-30-exercise-01-client-response) · [English](README.md)

## Что здесь нужно сделать

Запросить сведения о площадке у тестового upstream с фиксированным baseURL.

Меняйте только lesson.go. Остальные исходники и go.mod предоставлены.

Учебная нативная практика без публикации browser-runner. Не открывайте этот API без авторизации в интернете.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Неуспешный HTTP-код не принимается за данные
- Body закрывается
- URL берётся из конфигурации упражнения, а не из пользовательского ввода

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-30-exercise-01-client-response --single-branch https://github.com/angularWorkshop/go.git lesson-topic-30-exercise-01-client-response
cd lesson-topic-30-exercise-01-client-response
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
