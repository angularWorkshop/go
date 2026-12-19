# Отчёт за месяц без январских записей в декабре

**S13-T39-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/da55ffc9-3f82-46c4-8032-55dddcc82f6f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-39-exercise-02-period-and-pagination) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-39-exercise-02-period-and-pagination) · [English](README.md)

## Что здесь нужно сделать

Запрос строит одну страницу декабрьских броней. Сначала отбираются записи за период, затем применяется стабильный порядок, и только после этого выбирается страница.

## Карта проекта

- Реализация в эталоне: `query.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Как читать решение

Эталон использует полуоткрытый период, порядок `starts_at, id` и применяет `LIMIT` и `OFFSET` к уже отфильтрованным строкам.

## Что сверить в результате

- Начало декабря входит в период, начало января не входит.
- При одинаковом времени начала порядок уточняет `id`.
- Проверь результат на учебных данных из `provided/setup.sql`, не на основной базе.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-39-exercise-02-period-and-pagination --single-branch https://github.com/angularWorkshop/go.git answer-topic-39-exercise-02-period-and-pagination
cd answer-topic-39-exercise-02-period-and-pagination
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.

[Исходное условие](TASK.ru.md)
