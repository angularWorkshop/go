# Где оставить обычную функцию вместо generic-фреймворка

**S17-T53-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/ac04edd8-94da-465f-a1f0-1b92c4f9a367) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-53-exercise-02-generic-boundaries) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-53-exercise-02-generic-boundaries) · [English](README.md)

## Что здесь нужно сделать

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

Упростить переобобщённый каталог и оставить generic только в повторяющейся операции над списком.

Сохрани ID, Name, NameKey, Capacity, PriceCents и Equipment. Копируй Equipment найденной комнаты; проверь изменения в обе стороны. Убери Catalog с ключом, кодеком и фильтром, оставив обобщение только для списка.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.23.0`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Поведение каталога после упрощения прежнее
- Публичный API не требует лишних параметров типа
- Объяснение ссылается на конкретную убранную сложность

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-53-exercise-02-generic-boundaries --single-branch https://github.com/angularWorkshop/go.git answer-topic-53-exercise-02-generic-boundaries
cd answer-topic-53-exercise-02-generic-boundaries
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
