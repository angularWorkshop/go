package main

import (
	"context"
	"fmt"
)

func main() {
	answers, err := Process(context.Background(), []int{3, 1, 2}, 2, func(_ context.Context, value int) (int, error) { return value * 2, nil })
	fmt.Println(answers, err)
}
