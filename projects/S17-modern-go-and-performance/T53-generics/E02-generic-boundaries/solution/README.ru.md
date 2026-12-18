# Где оставить обычную функцию вместо generic-фреймворка

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

```text
node tools/verify-native-project.mjs S17-T53-E02 --logic-only
```

Дополнительно из S17: node verify-native.mjs --supplemental. Артефакты measurement находятся в evidence/. Живая advisory база, production PostgreSQL и браузерная публикация не подтверждены.

Упростить переобобщённый каталог и оставить generic только в повторяющейся операции над списком.

Сохрани ID, Name, NameKey, Capacity, PriceCents и Equipment. Копируй Equipment найденной комнаты; проверь изменения в обе стороны. Убери Catalog с ключом, кодеком и фильтром, оставив обобщение только для списка.
