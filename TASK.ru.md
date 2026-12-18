# Выбрать value receiver или pointer receiver

Старт объявляет сеттер с value receiver, поэтому изменение теряется в копии.

Получатель метода решает, читает метод комнату или меняет её.

Изменяй только main.go. Публичное соглашение: (Room).Label() string; (\*Room).SetCapacity(capacity int) error.

```text
Cedar: 8 seats
Cedar: 12 seats <nil>
```
