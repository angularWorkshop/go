# Передача RoomBook

## Воспроизведение

Работайте из корня S18-final-project в этом checkout. Нужны Docker Linux, закреплённые образы Go1.27.4/race и PostgreSQL17, а также offline cache fixtures/gomodcache. Выполните node verify-native.mjs S18-T60-E02. Verifier сам создаёт временную PostgreSQL, базы и Unix socket, затем удаляет свои ресурсы. Отсутствие cache или образа является ошибкой инфраструктуры, не PASS. Не используйте внешнюю базу или реальные credentials.

## Путь запроса

HTTP → strict JSON → verified session → service → PostgreSQL constraint → commit → response. Технические health-маршруты не требуют сессии. Приватный владелец берётся из проверенной сессии; admin имеет явно проверяемые полномочия.

## Правила и доказательства

- name: TrimSpace;ToLower;1..80-codepoints;global-key;no-NFC
- money: int64-BYN-kopecks;0..10000000
- id: positive-int64
- interval: UTC;[start,end);active-only
- owner: verified-session-only
- migration: repeatable;preserve-ID-display-name-history;locked-legacy
- evidence: local-author-only;not-public;not-production-ready
- limitations: public-runner;browser;HTTPS-cookie-proxy;rate-limit;security-audit;uncooperative-code

## Отчёт проверок

verification.json хранит реальные build/vet/race события, результаты эталона, альтернативы, стартера и мутантов, а также sourceHash. Не редактируйте receipt вместо повторного выполнения. Итоговая регрессионная группа отдельно учитывает unit, HTTP, race, PostgreSQL и безопасность; release receipt подтверждает только временный авторский стенд. Skip и not-run не считаются passed.

## Ограничения

Это подготовленный учебный код и локальные доказательства, не подтверждение публичного runner, браузерной среды, HTTPS proxy или production-ready. Rate limiting ещё не доказан; анализ логов не является полным аудитом безопасности. Shutdown требует кооперативной отмены операций и не является безопасным исполнителем произвольного кода. Применение к production, публикация, реальные credentials и миграция внешней базы не разрешены.
