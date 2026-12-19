# Передать правило расчёта как функцию

**S03-T08-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/c0b4d5d5-6f64-4af3-8e62-316c49fb8c76) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-08-exercise-02-callbacks-and-closures) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-08-exercise-02-callbacks-and-closures) · [English](README.md)

## Что здесь нужно сделать

Один из допустимых эталонов.

Передай правило, вызови его один раз и сохрани независимые замыкания.

Меняй только main.go. Публичное соглашение: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Собирающийся старт с незавершённой логикой.

Передай правило, вызови его один раз и сохрани независимые замыкания.

Меняй только main.go. Публичное соглашение: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```

## Что сверить в результате

- Оба правила применяются к переданному rate
- Нет глобальной изменяемой переменной
- Тело transform не дублируется в вызывающей функции

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-08-exercise-02-callbacks-and-closures --single-branch https://github.com/angularWorkshop/go.git answer-topic-08-exercise-02-callbacks-and-closures
cd answer-topic-08-exercise-02-callbacks-and-closures
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
