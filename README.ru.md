# Выделить расчёт стоимости в функцию

**S03-T07-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/c6c6caec-8ce6-4957-aac7-b51412916d88) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-07-exercise-01-parameters-and-return) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-07-exercise-01-parameters-and-return) · [English](README.md)

## Что здесь нужно сделать

Один из допустимых эталонов.

Параметры получают значения, а возвращаемая цена отделена от печати.

Меняй только main.go. Публичное соглашение: TotalPrice(rateCents int64, hours int) int64.

```text
Cost kopecks: 3897
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Собирающийся старт с незавершённой логикой.

Параметры получают значения, а возвращаемая цена отделена от печати.

Меняй только main.go. Публичное соглашение: TotalPrice(rateCents int64, hours int) int64.

```text
Cost kopecks: 3897
```

## Что сверить в результате

- Разные входы дают свои результаты
- Функция не печатает
- Аргументы не заменены захардкоженной суммой

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-07-exercise-01-parameters-and-return --single-branch https://github.com/angularWorkshop/go.git answer-topic-07-exercise-01-parameters-and-return
cd answer-topic-07-exercise-01-parameters-and-return
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
