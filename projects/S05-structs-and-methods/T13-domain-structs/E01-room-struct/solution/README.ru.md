# Заменить параллельные списки структурой Room

Старт принимает любую комнату в FilterRooms, не проверяет диапазоны в NewRoom и теряет NameKey.

Комната — значение с именованными полями, а проверка решает, имеет ли смысл это значение.

Изменяй только main.go. Публичное соглашение: Room; NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room,error); FilterRooms(rooms []Room, minSeats int) []Room.

```text
Cedar cedar 8 199 <nil>
1
```

Полные диапазоны входов и ограничения: ../theory.md и ../practice-contract.json. go.mod и доверенный harness предоставляет инфраструктура. Во встроенном терминале: npm run run для вывода, npm run format для gofmt, npm test для проверок. Сохранённый исходник автоматически перепроверяется.

Прямые нативные тесты: ../trusted-tests/lesson_test.go. Нативные проверки Go не подтверждают готовность браузерной или серверной среды.
