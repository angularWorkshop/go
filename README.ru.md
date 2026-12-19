# Отфильтровать список и не испортить исходник

**S04-T12-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/ef75e90c-6692-4fa5-acdb-f0f45f315ab6) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-12-exercise-01-filter-and-sort) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-12-exercise-01-filter-and-sort) · [English](README.md)

## Что здесь нужно сделать

Старт возвращает входной срез без фильтрации и сортировки, поэтому результат делит хранилище с входом.

Фильтр собирает новый срез, а slices.Sort упорядочивает числа по значению.

Изменяй только main.go. Публичное соглашение: FilterSeats(values []int, minSeats int) []int.

```text
[8 8 12]
[12 4 8 8]
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Результат независим от входного среза
- Порог включается, повторы сохраняются, порядок числовой
- Отсутствие совпадений даёт ненулевой пустой срез

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-12-exercise-01-filter-and-sort --single-branch https://github.com/angularWorkshop/go.git answer-topic-12-exercise-01-filter-and-sort
cd answer-topic-12-exercise-01-filter-and-sort
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
