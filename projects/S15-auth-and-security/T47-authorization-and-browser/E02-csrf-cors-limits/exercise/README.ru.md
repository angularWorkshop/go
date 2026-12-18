# CORS, CSRF и лимит — три разные проверки

Реализуйте в `protection.go` три функции:

1. `CORSHeaders(allowlist []string, origin string) (map[string]string, error)` — пустой origin означает
   запрос с того же источника и не нуждается в CORS-заголовках; origin вне списка даёт
   `ErrOriginNotAllowed` и пустые заголовки; разрешённому origin возвращается его собственный точный
   origin, плюс `Access-Control-Allow-Credentials: true` и `Vary: Origin`. Маска `*` вместе с credentials
   запрещена.
2. `CheckCSRF(sessionToken, cookieValue, headerValue string) error` — все три значения обязаны быть
   непустыми и совпадать, сравнение постоянным по времени; любой отказ — `ErrCSRFToken` без токена в тексте.
3. `Allow(l *Limiter, at time.Time) bool` — ведро на `Limiter.Capacity` токенов, восполняемое по одному токену
   за `Limiter.Refill`, с потолком на ёмкости и только по аргументу `at`.

Проверяйте результат командой `go test ./...`. Файлы `browser.go`, `sessions.go`, `schema.sql` и `go.mod` не меняйте.

Для go test нужна отдельная тестовая PostgreSQL и схема из schema.sql; переменная EDUTEC_TEST_DSN не должна указывать на production. Тесты прилагаются для воспроизведения, но grader использует свои неизменяемые копии.
