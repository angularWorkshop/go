# Проверить access JWT и действительность сессии

Проверяй JWT закреплённой библиотекой: allowlist HS256, подпись, exp, issuer и audience.

Свяжи sub с владельцем найденного sid, проверь срок и активность сессии, затем FamilyActive(sid, sub).

Проверь HTTP-сценарий: после UPDATE families SET active=false тот же подписанный Bearer-токен должен получить 401.

Редактируемые файлы: verify.go.

Для go test нужна отдельная тестовая PostgreSQL и схема из schema.sql; переменная EDUTEC_TEST_DSN не должна указывать на production. Тесты прилагаются для воспроизведения, но grader использует свои неизменяемые копии.
