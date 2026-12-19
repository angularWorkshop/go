# Принять JSON-запрос и создать комнату

**S09-T26-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/22386e85-2dda-48aa-a50f-75446f3a8645) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-26-exercise-01-create-room-http) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-26-exercise-01-create-room-http) · [English](README.md)

## Что здесь нужно сделать

Реализовать POST /rooms поверх готового каталога с кодом 201 и Location.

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

- Лишние JSON-поля отклоняются
- Возвращается новый положительный ID
- Ошибка не создаёт частичную запись

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-26-exercise-01-create-room-http --single-branch https://github.com/angularWorkshop/go.git answer-topic-26-exercise-01-create-room-http
cd answer-topic-26-exercise-01-create-room-http
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
