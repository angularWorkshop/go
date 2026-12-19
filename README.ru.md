# Получить бронь вместе с названием комнаты

**S13-T38-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/725fd33e-b405-4683-8874-814724e4370c) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-38-exercise-02-joins) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-38-exercise-02-joins) · [English](README.md)

## Что здесь нужно сделать

Меняйте только bookings.sql, rooms.sql. Подготовка и доверенные проверки предоставлены. Выполнение требует отдельной временной PostgreSQL, не рабочей БД.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `bookings.sql`, `rooms.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Что сверить в результате

- Нет декартова размножения
- Комната без броней остаётся в нужном отчёте
- Одинаковые названия полей явно квалифицированы

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-38-exercise-02-joins --single-branch https://github.com/angularWorkshop/go.git lesson-topic-38-exercise-02-joins
cd lesson-topic-38-exercise-02-joins
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
