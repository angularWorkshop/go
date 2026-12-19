# Защитить уникальность и целостность в базе

**S13-T40-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/9fce92f8-4439-4cfb-87c2-bb4d0c0c35ea) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-40-exercise-01-uniqueness-and-checks) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-40-exercise-01-uniqueness-and-checks) · [English](README.md)

## Что здесь нужно сделать

Меняйте только constraints.sql. Подготовка и доверенные проверки предоставлены. Выполнение требует отдельной временной PostgreSQL, не рабочей БД.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `constraints.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Как читать решение

Сравни прежде всего `constraints.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Дубли нормализованного ключа запрещены
- Цена 0 допустима, отрицательная нет
- Урок не обещает защиту пересечений обычным CHECK

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-40-exercise-01-uniqueness-and-checks --single-branch https://github.com/angularWorkshop/go.git answer-topic-40-exercise-01-uniqueness-and-checks
cd answer-topic-40-exercise-01-uniqueness-and-checks
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
