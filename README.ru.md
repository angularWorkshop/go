# Измерить время и аллокации без фиктивного ускорения

**S17-T55-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/f41d8acc-d53e-432b-b846-e173bc7edc73) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-55-exercise-01-benchmarks) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-55-exercise-01-benchmarks) · [English](README.md)

## Что здесь нужно сделать

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

Добавить benchmark сериализации списка комнат и сравнить два варианта на фиксированных наборах.

Каждый JSON-объект содержит ровно id, name, capacity, priceCents, включая нулевую цену. NameKey и Equipment не раскрываются. Пробелы JSON допустимы. После реального benchmark прочитай evidence/interpretation.ru.md.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.23.0`. Проверь командой `go version`.

## Что сверить в результате

- Оба варианта сериализации дают семантически одинаковый JSON
- Измерение действительно запущено и записано
- Проверка не требует точного числа наносекунд на операцию

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-55-exercise-01-benchmarks --single-branch https://github.com/angularWorkshop/go.git lesson-topic-55-exercise-01-benchmarks
cd lesson-topic-55-exercise-01-benchmarks
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
