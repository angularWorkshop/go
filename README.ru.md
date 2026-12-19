# Защитить соединение от медленного клиента

**S16-T51-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/8e9a6524-67d5-49f6-a82c-fac42f7a4fd5) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-51-exercise-02-server-timeouts) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-51-exercise-02-server-timeouts) · [English](README.md)

## Что здесь нужно сделать

Это снимок solution урока S16-T51-E02. Редактируй только: main.go. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Это снимок exercise урока S16-T51-E02. Редактируй только: main.go. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

## Что сверить в результате

- заголовки не читаются бесконечно
- тайм-аут клиента и отказ upstream различимы
- нет обещания прервать произвольный CPU-код одним контекстом

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-51-exercise-02-server-timeouts --single-branch https://github.com/angularWorkshop/go.git answer-topic-51-exercise-02-server-timeouts
cd answer-topic-51-exercise-02-server-timeouts
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
