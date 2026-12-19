# Развести методы и пути через ServeMux

**S09-T25-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/0d3eef6e-7685-426c-a3f2-4a038adba217) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-25-exercise-02-mux-and-paths) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-25-exercise-02-mux-and-paths) · [English](README.md)

## Что здесь нужно сделать

Добавить GET /rooms/{id}, отличая неверный ID, отсутствующую комнату и неподдерживаемый метод.

Меняйте только lesson.go; предоставленные проверки не заменяют доверенные тесты среды.

Это учебный API без авторизации. Не публикуйте его в интернете. Проверки локальные; браузерный native-runner ещё не подключён.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Неверный ID даёт 400
- Неизвестный ID даёт 404
- Неподходящий метод даёт 405 и корректный Allow

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-25-exercise-02-mux-and-paths --single-branch https://github.com/angularWorkshop/go.git lesson-topic-25-exercise-02-mux-and-paths
cd lesson-topic-25-exercise-02-mux-and-paths
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
