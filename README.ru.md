# Практикум: сводка без потери и дублирования данных

**S04-T12-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/69db87b1-d6b3-495c-ae2d-49a3615ca8fb) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-12-exercise-02-collection-report) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-12-exercise-02-collection-report) · [English](README.md)

## Что здесь нужно сделать

Старт возвращает длину имён вместо отобранного количества, нулевую сумму и сам входной срез меток.

Отчёт считает строки, места и метки по одному отбору данных.

Изменяй только main.go. Публичное соглашение: CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error).

```text
2 18 [Z] <nil>
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Несовпадение длин входов даёт нулевой результат и ошибку
- Счёт, сумма и метки считаются по одним и тем же отобранным строкам
- Метки нормализуются по ключу, а строк считается столько, сколько данных

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-12-exercise-02-collection-report --single-branch https://github.com/angularWorkshop/go.git answer-topic-12-exercise-02-collection-report
cd answer-topic-12-exercise-02-collection-report
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
