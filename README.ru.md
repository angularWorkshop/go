# Зарегистрировать пользователя без хранения пароля

**S15-T45-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/e931e38b-7d54-4cee-b0ce-203a11bc7973) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-45-exercise-01-registration-passwords) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-45-exercise-01-registration-passwords) · [English](README.md)

## Что здесь нужно сделать

Задача отделяет создание пользователя от обработки пароля. `Register` отвечает за порядок действий, а подготовленный `HashPassword` и хранилище берут на себя свои части работы.

## Карта проекта

- Реализация в эталоне: `register.go`.
- Файлы для чтения и проверки: `hash.go`, `store.go`, `go.mod`, `provided/schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Эталон проверяет имя, вызывает `HashPassword` и передаёт в `Store.Insert` только результат хеширования. Ошибки возвращаются без подмены.

## Что сверить в результате

- Пустое имя и слишком длинный пароль отклоняются до записи пользователя.
- Для вариантов имени ` Anna ` и `anna` должна действовать одна проверка уникальности.
- Проверяй, что в учебную таблицу попадает только запись хеша, а не исходный пароль.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-45-exercise-01-registration-passwords --single-branch https://github.com/angularWorkshop/go.git answer-topic-45-exercise-01-registration-passwords
cd answer-topic-45-exercise-01-registration-passwords
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Для собственной интеграционной проверки используй только отдельную учебную PostgreSQL и схему `provided/schema.sql`. Не подключай базу приложения: одна только сборка не выполняет запросы к базе.

[Исходное условие](TASK.ru.md)
