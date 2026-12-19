# Почему два среза меняют одни данные

**S04-T10-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/2105dc91-6122-4938-9fea-882689799bad) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-10-exercise-02-slice-aliasing) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-10-exercise-02-slice-aliasing) · [English](README.md)

## Что здесь нужно сделать

Старт возвращает тот же срез вместо клона, поэтому изменение результата меняет исходные данные.

Клон и префикс существуют в собственном хранилище, nil остаётся nil.

Изменяй только main.go. Публичное соглашение: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).

```text
[4 7 2] [99 7]
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Клон содержит равные элементы в независимом хранилище
- nil отличается от пустого среза, границы n проверяются
- Префикс не делит хранилище с входом даже при запасе ёмкости

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-10-exercise-02-slice-aliasing --single-branch https://github.com/angularWorkshop/go.git answer-topic-10-exercise-02-slice-aliasing
cd answer-topic-10-exercise-02-slice-aliasing
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
