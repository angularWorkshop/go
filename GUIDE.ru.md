# Передать проект и объяснить принятые решения

**S18-T60-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/bce3b296-35db-40af-b302-5e6d55a6f570) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-60-exercise-02-final-handoff) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-60-exercise-02-final-handoff) · [English](GUIDE.md)

## Что здесь нужно сделать

Этот файл даёт навигацию по заданию. `README.md` и `README.ru.md` в самой ветке остаются частью работы ученика.

HTTP → strict JSON → verified session → service → PostgreSQL constraint → commit → response. Технические health-маршруты не требуют сессии. Приватный владелец берётся из проверенной сессии; admin имеет явно проверяемые полномочия.

Это подготовленный учебный код и локальные доказательства, не подтверждение публичного runner, браузерной среды, HTTPS proxy или production-ready. Rate limiting ещё не доказан; анализ логов не является полным аудитом безопасности. Shutdown требует кооперативной отмены операций и не является безопасным исполнителем произвольного кода. Применение к production, публикация, реальные credentials и миграция внешней базы не разрешены.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `README.md`, `README.ru.md`, `handoff.json`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `README.md`, `README.ru.md`, `handoff.json` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Другой проверяющий воспроизводит запуск на временном стенде
- RU/EN описывают одинаковое поведение
- Итог не обещает гарантии, которые не проверялись

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-60-exercise-02-final-handoff --single-branch https://github.com/angularWorkshop/go.git answer-topic-60-exercise-02-final-handoff
cd answer-topic-60-exercise-02-final-handoff
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
