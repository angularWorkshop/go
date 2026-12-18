# Найти горячий участок по профилю

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

```text
node tools/verify-native-project.mjs S17-T55-E02 --logic-only
```

Дополнительно из S17: node verify-native.mjs --supplemental. Артефакты measurement находятся в evidence/. Живая advisory база, production PostgreSQL и браузерная публикация не подтверждены.

Снять профиль подготовленного медленного отчёта и исправить подтверждённое лишнее копирование.

Снимай CPU до/после отдельно от полного учёта памяти. Прочитай evidence/interpretation.ru.md, cpu-top.txt, alloc-top.txt и copy-site.txt. Время запуска с учётом каждой аллокации не является CPU-доказательством.
