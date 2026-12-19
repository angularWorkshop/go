# Проверить зависимости и безопасно обновить пакет

**S17-T56-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/d7d2808d-0e27-4a85-9ee1-8b598784ff5b) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-56-exercise-01-dependency-checks) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-56-exercise-01-dependency-checks) · [English](README.md)

## Что здесь нужно сделать

Самостоятельный нативный модуль Go. Локальная проверка не является опубликованным GO_ADVANCED runner.

Разрешённые файлы и ручные критерии перечислены в practice-contract.json. Trusted tests устанавливаются авторским verifier, тесты учащегося не считаются доверенными.

Синтаксис переменных выше рассчитан на POSIX shell закреплённого контейнера. Хостовый Go не заменяет pinned proof.

Из корня authoring:

Разобрать подготовленный advisory и обновить разрешённую зависимость на стенде по закреплённому отчёту.

Trusted harness задаёт GOFLAGS=-modcacherw в собственном временном кеше; consumer сохраняет -mod=readonly. Неверная сумма должна отвергаться самим Go. Успех требует корректной очистки TempDir.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `dependency/go.mod`, `dependency/go.sum`, `review.json`.
- Файлы для чтения и проверки: `dependency/consumer_test.go`, `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.23.0`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `dependency/go.mod`, `dependency/go.sum`, `review.json` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Прежние сценарии потребителя остаются зелёными
- Версия пакета и контрольные суммы обновлены согласованно
- Дата отчёта указана, отсутствие сетевой проверки не скрыто

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-56-exercise-01-dependency-checks --single-branch https://github.com/angularWorkshop/go.git answer-topic-56-exercise-01-dependency-checks
cd answer-topic-56-exercise-01-dependency-checks
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
