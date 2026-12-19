# Явные преобразования и границы чисел

**S02-T04-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2f79f18d-f50d-402b-9406-4c7657a95855/exercise/b1875392-302c-46b6-8c7d-712f6267fc1b) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-04-exercise-02-conversions-and-limits) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-04-exercise-02-conversions-and-limits) · [English](README.md)

## Что здесь нужно сделать

Собирающийся старт для S02-T04-E02. Исправь потерю копеек и покажи, что отбрасывает явное преобразование дроби.

Нужный stdout с переносом после последней строки:

```text
Cost kopecks: 3897
Whole sample hours: 3
Discarded hours: 0.75
```

Код завершения 0, stderr пустой; примени gofmt к main.go. Во встроенном терминале выполни npm run run для вывода, npm run format для gofmt и npm test для проверок. Среда автоматически перепроверяет сохранённый исходник. Проверки меняют объявления входов и наблюдают типы и значения публичных результатов. Копия готового вывода не является решением. Сохрани входы на отдельных строках с начальными значениями и последнюю скобку на своей строке.

В старте намеренно неверные вычисления. Он собирается, но должен проваливать целевые проверки.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Нет промежуточного float64 для денег
- Проверены граничные значения контракта
- Причина небезопасного преобразования объяснена

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch lesson-topic-04-exercise-02-conversions-and-limits --single-branch https://github.com/angularWorkshop/go.git lesson-topic-04-exercise-02-conversions-and-limits
cd lesson-topic-04-exercise-02-conversions-and-limits
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
