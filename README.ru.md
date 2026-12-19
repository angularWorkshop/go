# Проверить пароль и вернуть единый ответ при отказе

**S15-T45-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/095e544a-4113-45b6-b60f-cf9839740a14) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-45-exercise-02-login-verification) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-45-exercise-02-login-verification) · [English](README.md)

## Что здесь нужно сделать

`Authenticate` подтверждает, что пароль подходит зарегистрированному пользователю. Это ещё не проверка роли и не выдача сессии: здесь важно вернуть пользователя при успехе и один внешний отказ при ошибке.

## Карта проекта

- Меняй только: `login.go`.
- Файлы для чтения и проверки: `hash.go`, `store.go`, `register.go`, `session.go`, `go.mod`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Зарегистрированный пользователь с правильным паролем получает свою запись.
- Неверный пароль и неизвестный логин дают `ErrInvalidCredentials`; ошибка не содержит ни пароля, ни записи хеша.
- Для отсутствующего пользователя используется библиотечная проверка с `DummyHash`. Даже если сравнение с этой учебной записью успешно, вход без найденного пользователя запрещён.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-45-exercise-02-login-verification --single-branch https://github.com/angularWorkshop/go.git lesson-topic-45-exercise-02-login-verification
cd lesson-topic-45-exercise-02-login-verification
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Для собственной интеграционной проверки используй только отдельную учебную PostgreSQL и схему `provided/schema.sql`. Не подключай базу приложения: одна только сборка не выполняет запросы к базе.

[Исходное условие](TASK.ru.md)
