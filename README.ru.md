# Вернуть понятную ошибку валидации

**S03-T09-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/d88bfab3-4f8d-4811-a9ea-a534b49bb97a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-09-exercise-02-validation-errors) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-09-exercise-02-validation-errors) · [English](README.md)

## Что здесь нужно сделать

Собирающийся старт с незавершённой логикой.

Верни ошибку для каждого неверного аргумента, сохранив точную формулу успеха.

Меняй только main.go. Публичное соглашение: BookingCost(rate int64, hours int) (int64, error).

```text
Cost kopecks: 3897
Invalid: true
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Для каждого плохого аргумента есть отдельный случай
- Ошибка не проглатывается
- Допустимый результат не меняет формулу TotalPrice

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch lesson-topic-09-exercise-02-validation-errors --single-branch https://github.com/angularWorkshop/go.git lesson-topic-09-exercise-02-validation-errors
cd lesson-topic-09-exercise-02-validation-errors
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
