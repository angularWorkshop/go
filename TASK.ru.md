# Передать правило расчёта как функцию

Собирающийся старт с незавершённой логикой.

Передай правило, вызови его один раз и сохрани независимые замыкания.

Меняй только main.go. Публичное соглашение: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```
