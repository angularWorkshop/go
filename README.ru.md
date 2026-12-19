# Выбрать value receiver или pointer receiver

**S05-T15-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/bb0c9da9-1b78-45a7-b938-9826fa50da2e) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-15-exercise-01-method-receivers) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-15-exercise-01-method-receivers) · [English](README.md)

## Что здесь нужно сделать

Старт объявляет сеттер с value receiver, поэтому изменение теряется в копии.

Получатель метода решает, читает метод комнату или меняет её.

Изменяй только main.go. Публичное соглашение: (Room).Label() string; (\*Room).SetCapacity(capacity int) error.

```text
Cedar: 8 seats
Cedar: 12 seats <nil>
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Label форматирует метку из текущих полей и не меняет комнату
- SetCapacity меняет вместимость оригинала в допустимых границах и только это поле
- nil-получатель и недопустимая вместимость возвращают ошибку без изменения полей

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-15-exercise-01-method-receivers --single-branch https://github.com/angularWorkshop/go.git answer-topic-15-exercise-01-method-receivers
cd answer-topic-15-exercise-01-method-receivers
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
