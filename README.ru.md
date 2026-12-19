# Где хранится значение: var, := и const

**S01-T02-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/71a940ba-8b39-4340-baa4-b278b3f330e7) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-02-exercise-01-variables) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-02-exercise-01-variables) · [English](README.md)

## Что здесь нужно сделать

Это стартовый проект урока S01-T02-E01.

Редактируй main.go в браузерной среде курса. «Запустить» показывает вывод, «Проверить» проверяет контракт урока, «Форматировать» вызывает gofmt. Локальная установка не нужна.

Ожидаемый stdout:

```text
Venue: Cedar
Rooms: 8
Available: 5
```

Стартер компилируется, но проходит только 8 из 11 проверок. Эталон проходит все 11.

Меняется только main.go. go.mod и доверенные проверки предоставляет среда.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Каждая строка отчёта берётся из объявления: проверка меняет значение в объявлении и ждёт другой строки
- Число из объявления не набрано заново внутри текста в кавычках
- Каждое объявленное имя используется

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch lesson-topic-02-exercise-01-variables --single-branch https://github.com/angularWorkshop/go.git lesson-topic-02-exercise-01-variables
cd lesson-topic-02-exercise-01-variables
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
