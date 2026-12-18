# Прочитать и написать небольшой iterator

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

```text
node tools/verify-native-project.mjs S17-T54-E01 --logic-only
```

Дополнительно из S17: node verify-native.mjs --supplemental. Артефакты measurement находятся в evidence/. Живая advisory база, production PostgreSQL и браузерная публикация не подтверждены.

Написать iterator комнат из независимого снимка и проверить досрочный break.

Копируй Equipment при создании И при каждой выдаче. Изменения источника или выданного оборудования не меняют повторный обход. Сохрани все канонические поля, nil/пустой список, сортировку и немедленную остановку.
