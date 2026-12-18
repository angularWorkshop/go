# Выбрать value receiver или pointer receiver

Старт объявляет сеттер с value receiver, поэтому изменение теряется в копии.

Получатель метода решает, читает метод комнату или меняет её.

Изменяй только main.go. Публичное соглашение: (Room).Label() string; (\*Room).SetCapacity(capacity int) error.

```text
Cedar: 8 seats
Cedar: 12 seats <nil>
```

Полные диапазоны входов и ограничения: ../theory.md и ../practice-contract.json. go.mod и доверенный harness предоставляет инфраструктура. Во встроенном терминале: npm run run для вывода, npm run format для gofmt, npm test для проверок. Сохранённый исходник автоматически перепроверяется.

Прямые нативные тесты: ../trusted-tests/lesson_test.go. Нативные проверки Go не подтверждают готовность браузерной или серверной среды.
