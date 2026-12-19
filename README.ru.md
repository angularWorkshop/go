# Выделить повторяющийся алгоритм через type parameter

**S17-T53-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/5610491c-972b-449b-8d6b-bd72b4b86ecc) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-53-exercise-01-type-parameters) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-53-exercise-01-type-parameters) · [English](README.md)

## Что здесь нужно сделать

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

Реализовать Contains[T comparable] и Deduplicate[T comparable] с сохранением порядка.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.23.0`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Один и тот же алгоритм проверяется на int и на string
- Тип без отношения равенства не принимается ограничением comparable
- Реализация не обходит проверку типов через interface{} и reflect

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-53-exercise-01-type-parameters --single-branch https://github.com/angularWorkshop/go.git answer-topic-53-exercise-01-type-parameters
cd answer-topic-53-exercise-01-type-parameters
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
