# Passing a calculation rule as a function

Compiling starter with incomplete logic.

Pass a rule, call it once, and preserve independent closures.

Edit only main.go. Public agreement: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```
