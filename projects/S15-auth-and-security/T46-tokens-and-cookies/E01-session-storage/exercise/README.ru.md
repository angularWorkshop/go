# Создать opaque refresh-токен и защищённую cookie

Создай случайный токен и сохрани только digest; вызови SaveFamily и верни токен лишь после успешной фиксации.

Передавай одни и те же часы в IssueSession и SessionCookie(raw, ttl, now); выставь HttpOnly, Secure, SameSite и Path /api/v1/auth.

CurrentSession проверяет также FamilyActive(session.ID, session.UserID); ошибка записи семейства не должна оставлять сессию.

Редактируемые файлы: session.go.

Для go test нужна отдельная тестовая PostgreSQL и схема из schema.sql; переменная EDUTEC_TEST_DSN не должна указывать на production. Тесты прилагаются для воспроизведения, но grader использует свои неизменяемые копии.
