# Прочитать EXPLAIN и выбрать индекс по запросу

**S13-T40-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/623b59cc-5257-4013-b17d-0c1ffd30c38a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-40-exercise-02-indexes-explain) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-40-exercise-02-indexes-explain) · [English](README.md)

## Что здесь нужно сделать

Меняйте только index.sql. Подготовка и доверенные проверки предоставлены. Выполнение требует отдельной временной PostgreSQL, не рабочей БД.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `index.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Как читать решение

Сравни прежде всего `index.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Объяснены условия применения индекса
- Нет требования точных миллисекунд
- ANALYZE применяется только к SELECT, изменяющие запросы здесь не исполняются

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-40-exercise-02-indexes-explain --single-branch https://github.com/angularWorkshop/go.git answer-topic-40-exercise-02-indexes-explain
cd answer-topic-40-exercise-02-indexes-explain
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
