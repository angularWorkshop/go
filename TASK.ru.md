# Отличить отсутствующий ключ от нулевого значения

Старт считает ключ присутствия по ненулевому значению и совсем не удаляет элементы.

map хранит значения по ключам, а наличие ключа проверяется вторым результатом.

Изменяй только main.go. Публичное соглашение: CountFloors(floors []int) map[int]int; FloorCount(counts map[int]int, floor int) (int, bool); RemoveFloor(counts map[int]int, floor int).

```text
2 true
0 false
```
