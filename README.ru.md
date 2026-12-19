# Связать бронь с комнатой и пользователем

**S13-T38-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/59d828d1-3a71-43b5-8b39-4de3e1e43a76) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-38-exercise-01-foreign-keys) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-38-exercise-01-foreign-keys) · [English](README.md)

## Что здесь нужно сделать

Меняйте только schema.sql. Подготовка и доверенные проверки предоставлены. Выполнение требует отдельной временной PostgreSQL, не рабочей БД.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `schema.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Что сверить в результате

- Несуществующая комната отклонена
- Комната с бронями не удаляется
- Удаление пользователя не стирает историю каскадом

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-38-exercise-01-foreign-keys --single-branch https://github.com/angularWorkshop/go.git lesson-topic-38-exercise-01-foreign-keys
cd lesson-topic-38-exercise-01-foreign-keys
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
