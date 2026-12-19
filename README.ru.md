# Создать таблицу и понять NULL

**S13-T37-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/c96856ed-ef2b-4b38-8b97-e30ea8617a1c) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-37-exercise-01-tables-types-nulls) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-37-exercise-01-tables-types-nulls) · [English](README.md)

## Что здесь нужно сделать

Меняйте только schema.sql. Задание выполняется в новой временной PostgreSQL, не в рабочей базе. Подключение и доверенные проверки предоставляются средой. Нет необходимости писать Go-файл ради SQL-задания.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `schema.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Как читать решение

Сравни прежде всего `schema.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Типы соответствуют контракту
- Обязательные поля NOT NULL
- Недопустимая вместимость отклоняется ограничением CHECK

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-37-exercise-01-tables-types-nulls --single-branch https://github.com/angularWorkshop/go.git answer-topic-37-exercise-01-tables-types-nulls
cd answer-topic-37-exercise-01-tables-types-nulls
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
