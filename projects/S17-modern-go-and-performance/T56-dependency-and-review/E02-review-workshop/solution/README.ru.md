# Практикум: проверить код, сгенерированный ИИ

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -race -count=1 ./...
go vet ./...
```

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

```text
node tools/verify-native-project.mjs S17-T56-E02 --logic-only --race
```

Дополнительно из S17: node verify-native.mjs --supplemental. Артефакты measurement находятся в evidence/. Живая advisory база, production PostgreSQL и браузерная публикация не подтверждены.

Найти в подготовленном изменении утечку Rows, неверную границу даты, потерю context и гонку check-then-act.
