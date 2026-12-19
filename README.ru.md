# Вернуть ответ из HTTP-обработчика

**S09-T25-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/d539e443-6df5-4292-a3fc-6482442bdc6f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-25-exercise-01-http-handler) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-25-exercise-01-http-handler) · [English](README.md)

## Что здесь нужно сделать

HTTP-обработчик можно проверить без запущенного сервера: тест вызывает его с запросом и читает статус, заголовки и тело ответа.

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Работай в `lesson.go`; вспомогательные файлы и проверки уже есть.
- Сверяй статус, тип содержимого и тело отдельно: правильное тело не компенсирует неверный статус.
- Не открывай порт только ради теста обработчика.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-25-exercise-01-http-handler --single-branch https://github.com/angularWorkshop/go.git lesson-topic-25-exercise-01-http-handler
cd lesson-topic-25-exercise-01-http-handler
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

[Исходное условие](TASK.ru.md)
