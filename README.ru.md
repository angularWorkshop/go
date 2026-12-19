# Почему := создал не ту переменную

**S03-T08-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/b705c587-9f4f-4e75-a316-c864cbbc3aa3) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-08-exercise-01-scope-and-shadowing) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-08-exercise-01-scope-and-shadowing) · [English](README.md)

## Что здесь нужно сделать

Один из допустимых эталонов.

Исправь затенение итоговой цены и сохрани обе ветки.

Меняй только main.go. Публичное соглашение: DiscountPrice(rateCents int64, discountCents int64, eligible bool) int64.

```text
Discounted: 800
Regular: 1000
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Собирающийся старт с незавершённой логикой.

Исправь затенение итоговой цены и сохрани обе ветки.

Меняй только main.go. Публичное соглашение: DiscountPrice(rateCents int64, discountCents int64, eligible bool) int64.

```text
Discounted: 800
Regular: 1000
```

## Что сверить в результате

- Итоговая цена действительно меняется
- Ветка без скидки сохранена
- Регрессия ловит прежнее затенение

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-08-exercise-01-scope-and-shadowing --single-branch https://github.com/angularWorkshop/go.git answer-topic-08-exercise-01-scope-and-shadowing
cd answer-topic-08-exercise-01-scope-and-shadowing
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
