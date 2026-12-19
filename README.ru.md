# Собрать список: array, slice, append и range

**S04-T10-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/8f28b8c7-4504-434b-bb8f-3a0567366f7c) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-10-exercise-01-slice-basics) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-10-exercise-01-slice-basics) · [English](README.md)

## Что здесь нужно сделать

Старт теряет третий аргумент в BuildSeats и складывает индексы вместо значений в SumSeats.

Срез хранит элементы, а sum считает по элементам, а не по индексам.

Изменяй только main.go. Публичное соглашение: BuildSeats(first, second, extra int) []int; SumSeats(values []int) int.

```text
[4 7 2] 13
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Суммирование работает для nil и пустого среза
- BuildSeats сохраняет третий аргумент в независимом срезе
- Сумма считается по элементам и не меняет вход

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-10-exercise-01-slice-basics --single-branch https://github.com/angularWorkshop/go.git answer-topic-10-exercise-01-slice-basics
cd answer-topic-10-exercise-01-slice-basics
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
