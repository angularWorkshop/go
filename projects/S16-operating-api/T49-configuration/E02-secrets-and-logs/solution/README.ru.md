# Не отправить секрет в Git, ответ или лог

Это снимок solution урока S16-T49-E02. Редактируй только: main.go, .env.example. Не меняй go.mod и доверенные тесты.

Используй закреплённый Go 1.27.4: `gofmt -w main.go`, `go test -count=1 ./...`, затем `go vet ./...`. Сначала прочитай ../theory.md и ../practice-contract.json. Starter компилируется и падает на поведении; эталон проходит.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.
