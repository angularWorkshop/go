# Посчитать загрузку через GROUP BY

**S13-T39-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/4c1cf1f1-35b3-41c4-bcc0-ae85f2fa91d0) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-39-exercise-01-grouping) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-39-exercise-01-grouping) · [English](README.md)

## Что здесь нужно сделать

Меняйте только query.sql, busy.sql. Подготовка и доверенные проверки предоставлены. Выполнение требует отдельной временной PostgreSQL, не рабочей БД.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `query.sql`, `busy.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Как читать решение

Сравни прежде всего `query.sql`, `busy.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Нет ложной единицы из LEFT JOIN
- Отменённые брони исключены
- Комнаты с нулём присутствуют

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-39-exercise-01-grouping --single-branch https://github.com/angularWorkshop/go.git answer-topic-39-exercise-01-grouping
cd answer-topic-39-exercise-01-grouping
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
