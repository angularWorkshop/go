# Что именно копируется при передаче структуры

**S05-T13-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/274431b0-d184-4969-acdf-6e730697fab0) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-13-exercise-02-value-copy) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-13-exercise-02-value-copy) · [English](README.md)

## Что здесь нужно сделать

Старт возвращает тот же Room, поэтому Equipment обеих сторон меняется вместе.

Копия скаляров не копирует массив среза: независимость надо создать явно.

Изменяй только main.go. Публичное соглашение: CloneRoom(room Room) Room.

```text
Cedar [screen] Pine [board]
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- CloneRoom переносит все поля и меняет копию независимо от оригинала
- Equipment получает собственное хранилище, включая запас ёмкости
- nil-оборудование остаётся nil, пустое — ненулевым пустым

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-13-exercise-02-value-copy --single-branch https://github.com/angularWorkshop/go.git answer-topic-13-exercise-02-value-copy
cd answer-topic-13-exercise-02-value-copy
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
