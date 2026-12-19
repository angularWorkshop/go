# Проект: законченный CRUD комнат

**S09-T27-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/ca88f4b4-16fa-48a0-9e9a-d4a3f0b6f2d4) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-27-exercise-02-rooms-crud) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-27-exercise-02-rooms-crud) · [English](README.md)

## Что здесь нужно сделать

Завершить GET, POST, PUT и DELETE /rooms без БД и без авторизации; явно пометить учебный API непубличным.

Меняйте только lesson.go; предоставленные проверки не заменяют доверенные тесты среды.

Это учебный API без авторизации. Не публикуйте его в интернете. Проверки локальные; браузерный native-runner ещё не подключён.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Нормализованные дубли дают 409
- Повторное удаление даёт 404 по контракту
- Все endpoint-тесты исполняются через настоящий ServeMux

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-27-exercise-02-rooms-crud --single-branch https://github.com/angularWorkshop/go.git answer-topic-27-exercise-02-rooms-crud
cd answer-topic-27-exercise-02-rooms-crud
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
