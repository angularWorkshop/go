# Ограничить ожидание и объём чужого ответа

**S10-T30-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/a6c82b50-7147-4ec8-adc2-a64a8b214ed2) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-30-exercise-02-client-timeouts) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-30-exercise-02-client-timeouts) · [English](README.md)

## Что здесь нужно сделать

Исправить зависающий клиент: задать timeout, обнаружить слишком большой ответ и сохранить причину отказа.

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

- Медленный upstream ограничен
- Лишний объём не молча усекается
- Ошибка не превращается в пустой успешный объект

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-30-exercise-02-client-timeouts --single-branch https://github.com/angularWorkshop/go.git answer-topic-30-exercise-02-client-timeouts
cd answer-topic-30-exercise-02-client-timeouts
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
