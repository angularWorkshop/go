# Проверить зависимости и безопасно обновить пакет

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

```text
node tools/verify-native-project.mjs S17-T56-E01 --logic-only
```

Дополнительно из S17: node verify-native.mjs --supplemental. Артефакты measurement находятся в evidence/. Живая advisory база, production PostgreSQL и браузерная публикация не подтверждены.

Разобрать подготовленный advisory и обновить разрешённую зависимость на стенде по закреплённому отчёту.

Trusted harness задаёт GOFLAGS=-modcacherw в собственном временном кеше; consumer сохраняет -mod=readonly. Неверная сумма должна отвергаться самим Go. Успех требует корректной очистки TempDir.
