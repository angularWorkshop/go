# Собрать список: array, slice, append и range

Старт теряет третий аргумент в BuildSeats и складывает индексы вместо значений в SumSeats.

Срез хранит элементы, а sum считает по элементам, а не по индексам.

Изменяй только main.go. Публичное соглашение: BuildSeats(first, second, extra int) []int; SumSeats(values []int) int.

```text
[4 7 2] 13
```

Полные диапазоны входов и ограничения: ../theory.md и ../practice-contract.json. go.mod и доверенный harness предоставляет инфраструктура. Во встроенном терминале: npm run run для вывода, npm run format для gofmt, npm test для проверок. Сохранённый исходник автоматически перепроверяется.

Прямые нативные тесты: ../trusted-tests/lesson_test.go. Нативные проверки Go не подтверждают готовность браузерной или серверной среды.
