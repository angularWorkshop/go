# Разобрать число и обработать ошибку

**S03-T09-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/7989ce46-556e-4926-9387-e15a3b1b59c5) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-09-exercise-01-parse-input) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-09-exercise-01-parse-input) · [English](README.md)

## Что здесь нужно сделать

Собирающийся старт с незавершённой логикой.

Верни ошибку разбора и не смешивай её с диапазоном вместимости.

Меняй только main.go. Публичное соглашение: ParseCapacity(raw string) (int, error).

```text
Capacity: 24
Invalid: true
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Пустая и нечисловая строка дают ошибку
- 0 отличается от ошибки разбора
- Успешный результат не сопровождается ошибкой

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch lesson-topic-09-exercise-01-parse-input --single-branch https://github.com/angularWorkshop/go.git lesson-topic-09-exercise-01-parse-input
cd lesson-topic-09-exercise-01-parse-input
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
