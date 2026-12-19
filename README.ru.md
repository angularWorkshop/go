# Практикум: проверить код, сгенерированный ИИ

**S17-T56-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/3cddebe5-f406-4e9d-9381-6db6f7d67c23) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-56-exercise-02-review-workshop) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-56-exercise-02-review-workshop) · [English](README.md)

## Что здесь нужно сделать

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

Найти в подготовленном изменении утечку Rows, неверную границу даты, потерю context и гонку check-then-act.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.23.0`. Проверь командой `go version`.

## Что сверить в результате

- Все четыре дефекта воспроизведены наблюдениями
- Каждая регрессия падает до исправления
- Проверка поведения не подменена правками стиля

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-56-exercise-02-review-workshop --single-branch https://github.com/angularWorkshop/go.git lesson-topic-56-exercise-02-review-workshop
cd lesson-topic-56-exercise-02-review-workshop
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
