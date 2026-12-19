# Прочитать и изменить строки через SQL

**S13-T37-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/b3cb57b6-a84e-45b4-a790-aa2448c80594) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-37-exercise-02-select-and-change) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-37-exercise-02-select-and-change) · [English](README.md)

## Что здесь нужно сделать

Меняйте четыре SQL-файла. Порядок проверки: update, insert, list, delete дважды, list повторно. Подготовка базы и доверенные проверки предоставлены. Каждый вариант начинает новую временную базу; рабочая база не используется.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `update.sql`, `insert.sql`, `delete.sql`, `list.sql`.
- Файлы для чтения и проверки: `provided/setup.sql`.

## Как читать решение

Сравни прежде всего `update.sql`, `insert.sql`, `delete.sql`, `list.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Изменяется только нужный ID
- Порядок стабилен
- Удаление отсутствующей строки не выдаётся за удалённую запись

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-37-exercise-02-select-and-change --single-branch https://github.com/angularWorkshop/go.git answer-topic-37-exercise-02-select-and-change
cd answer-topic-37-exercise-02-select-and-change
```

Для работы с SQL используй **отдельную учебную PostgreSQL 17**, без реальных данных. `EDUTEC_TEST_DSN` должна указывать только на неё: проверки могут записывать и сбрасывать учебные таблицы.

Открой `psql` с учебным DSN. При необходимости загрузи исходные данные из `provided/setup.sql`; для заданий на создание схемы проверь, что учебная база пустая. Затем выполни нужный SQL-файл и сверь строки, порядок или ограничения с условием.
