package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("Синонимы целых типов\n")

	fmt.Println("byte    - int8")
	fmt.Println("rune    - int32")
	fmt.Println("int     - int32, или int64, в зависимости от ОС")
	fmt.Println("uint    - uint32, или uint64, в зависимости от ОС")

	fmt.Println("\nПорівнюємо максимальні int значення")
	fmt.Println("Значення int32", math.MaxInt32)
	fmt.Println("Значення int64", math.MaxInt64)
	fmt.Println("Значення int", math.MaxInt)
	fmt.Println("Розрядність ОС - 64")
}
