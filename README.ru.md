# Подменить источник времени и хранилище

**S08-T23-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/ec8051fc-0241-4cbd-b99c-6f7c88f6e883) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-23-exercise-01-fakes-and-clocks) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-23-exercise-01-fakes-and-clocks) · [English](README.md)

## Что здесь нужно сделать

Меняй только permit_test.go. Рабочий код и модуль неизменны.

gofmt -w permit_test.go; go test -count=1 ./... .

Доверенная оценка хранится отдельно: она запускает неизменные тесты на правильном коде и мутантах. Пустые тесты не означают принятие. Нативная браузерная среда ещё не опубликована.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `permit_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `permit_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Граница времени проверена без Sleep
- Фейк не скрывает ошибки
- Повторный запуск даёт тот же результат

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-23-exercise-01-fakes-and-clocks --single-branch https://github.com/angularWorkshop/go.git answer-topic-23-exercise-01-fakes-and-clocks
cd answer-topic-23-exercise-01-fakes-and-clocks
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
