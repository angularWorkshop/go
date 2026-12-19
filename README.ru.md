# Проверить access JWT и действительность сессии

**S15-T46-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/dcd9ec36-bae2-4897-8917-5b58034bebec) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-46-exercise-02-jwt-validation) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-46-exercise-02-jwt-validation) · [English](README.md)

## Что здесь нужно сделать

У корректно подписанного JWT и действующей сессии разные сроки жизни. Проверка подписи и claims нужна, но она не заменяет проверку отзыва в хранилище.

## Карта проекта

- Реализация в эталоне: `verify.go`.
- Файлы для чтения и проверки: `database_test.go`, `family_test.go`, `go.mod`, `jwt_test.go`, `review_policy_test.go`, `schema.sql`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Эталон использует закреплённую JWT-библиотеку и разрешённый алгоритм, затем сверяет активность и владельца сессии и её семейства.

## Что сверить в результате

- Неверные `iss`, `aud` или истёкший `exp` должны приводить к отказу.
- Пользователь из `sub` должен совпадать с владельцем сессии из `sid`.
- После отключения тестового семейства прежний подписанный токен должен получить `401`.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-46-exercise-02-jwt-validation --single-branch https://github.com/angularWorkshop/go.git answer-topic-46-exercise-02-jwt-validation
cd answer-topic-46-exercise-02-jwt-validation
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

[Исходное условие](TASK.ru.md)
