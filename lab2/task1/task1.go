package main

import "fmt"

func main() {
	var min = minValue(0.1, -7, 2)
	fmt.Println("Мінімальне значення", min)
	var mean = meanValue(14, 102, 501)
	fmt.Println("Середнє значення", mean)
	var eq = equationOfFist(6, 10, 5)
	fmt.Println("Рівняння першого порядку: y=kx+b. \ny=", eq)
}

func minValue(a1 float32, a2 float32, a3 float32) float32 {
	var min float32
	if a1 < a2 && a1 < a3 {
		min = a1
	} else if a2 < a1 && a2 < a3 {
		min = a2
	} else if a3 < a1 && a3 < a2 {
		min = a3
	}
	return min
}

func meanValue(b1 float32, b2 float32, b3 float32) float32 {
	var mean = (b1 + b2 + b3) / 3
	return mean
}

func equationOfFist(k float32, x float32, b float32) float32 {
	var y = k*x + b
	return y
}
