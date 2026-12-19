# Разобрать фильтры, сортировку и пагинацию

**S09-T27-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/12ac95c5-d8f3-46b1-8bd4-928932bbce61) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-27-exercise-01-query-pagination) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-27-exercise-01-query-pagination) · [English](README.md)

## Что здесь нужно сделать

Реализовать GET /rooms с q, minCapacity, sort, limit и offset по общему контракту.

Меняйте только lesson.go; предоставленные проверки не заменяют доверенные тесты среды.

Это учебный API без авторизации. Не публикуйте его в интернете. Проверки локальные; браузерный native-runner ещё не подключён.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Неверный query даёт 400
- Порядок стабилен при равных ценах
- Total считается до пагинации

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-27-exercise-01-query-pagination --single-branch https://github.com/angularWorkshop/go.git lesson-topic-27-exercise-01-query-pagination
cd lesson-topic-27-exercise-01-query-pagination
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
