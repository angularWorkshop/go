# Передать адрес, чтобы изменить исходную комнату

**S05-T14-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/66b9b9e9-0ef5-4e9b-b8e4-2eb47d73570c) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-14-exercise-01-pointer-basics) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-14-exercise-01-pointer-basics) · [English](README.md)

## Что здесь нужно сделать

Старт записывает имя до проверки и не проверяет nil-получателя.

Метод с указателем меняет комнату вызывающего, но только после того, как имя прошло проверку.

Изменяй только main.go. Публичное соглашение: RenameRoom(room \*Room, name string) error.

```text
СОСНА сосна <nil>
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Переименование обновляет Name и NameKey переданной комнаты, сохраняя внутренние пробелы
- nil-комната и нарушенное имя отклоняются с ошибкой
- При ошибке комната остаётся прежней целиком

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-14-exercise-01-pointer-basics --single-branch https://github.com/angularWorkshop/go.git answer-topic-14-exercise-01-pointer-basics
cd answer-topic-14-exercise-01-pointer-basics
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
