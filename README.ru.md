# Отличить отсутствующий ключ от нулевого значения

**S04-T11-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/4ec9571e-60a9-4d9b-8a77-accb01298fcb) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-11-exercise-01-map-lookup) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-11-exercise-01-map-lookup) · [English](README.md)

## Что здесь нужно сделать

Старт считает ключ присутствия по ненулевому значению и совсем не удаляет элементы.

map хранит значения по ключам, а наличие ключа проверяется вторым результатом.

Изменяй только main.go. Публичное соглашение: CountFloors(floors []int) map[int]int; FloorCount(counts map[int]int, floor int) (int, bool); RemoveFloor(counts map[int]int, floor int).

```text
2 true
0 false
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Чтение различает отсутствующий ключ и сохранённый ноль
- Счётчики собираются для любого входа, включая nil
- Удаление и сравнение карт не зависят от порядка вставки

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-11-exercise-01-map-lookup --single-branch https://github.com/angularWorkshop/go.git answer-topic-11-exercise-01-map-lookup
cd answer-topic-11-exercise-01-map-lookup
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
