# Ограничить тело и вернуть единый формат ошибки

**S09-T26-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/49b3a5f2-dc7a-49d5-a0ff-60254551b3ff) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-26-exercise-02-error-responses) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-26-exercise-02-error-responses) · [English](README.md)

## Что здесь нужно сделать

Собрать единый JSON-ответ ошибки и обработать превышение тела, неверный тип содержимого и плохие поля.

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

- Превышение лимита даёт 413
- Неверный Content-Type даёт 415
- Все ошибки имеют envelope error.code и error.message

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-26-exercise-02-error-responses --single-branch https://github.com/angularWorkshop/go.git answer-topic-26-exercise-02-error-responses
cd answer-topic-26-exercise-02-error-responses
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
