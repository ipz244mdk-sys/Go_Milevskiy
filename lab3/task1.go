package main

import "math"
import "fmt"


func main() {
	var x0 int32 = 0
	var arr []int32
	RandomValue(x0, arr)
	Reverse(arr)
	var freq []int32
	for i := 0; i < len(arr); i++ {
		freq[i] = Frequency(arr, arr[i])
		fmt.Printf("№ %d %d К-ть повторів: %d Статична ймовірність: %f", i+1, arr[i], freq[i], float32(freq[i])/40000)
	}
	fmt.Printf("\nМатематичне сподівання випадкових величин: %v", MathExp(arr, freq))
	var dysp float64
	for i := 0; i <= 10; i++ {
		dysp += math.Pow(float64(i)-MathExp(arr, freq), 2) * float64(freq[i]) / 40000
	}
	fmt.Printf("\nДисперсія псевдовипадкових величин: %f", dysp)
	fmt.Printf("\nСередньоквадратичне відхилення випадкових величин:: %f", Sigma(arr))
}

func RandomValue(x0 int32, arr []int32) {
	var a = 22695477
	var c = 1
	var k int
	var m = int32(math.Pow(2, 32))
	if k < 40000 {
		x0 = (int32(a)*x0 + int32(c)) % m
		k++
		RandomValue(x0, arr)
		arr[k-1] = x0 % 250
	} else {
		return
	}
}

func Frequency(arr []int32, numb int32) int32 {
	var freq int32
	for i := 0; i < 40000; i++ {
		if arr[i] == numb {
			freq++
		}
	}
	return freq
}

func MathExp(arr []int32, frequency []int32) float64 {
	var mathExp float64
	for i := 0; i < 40000; i++ {
		mathExp += float64(arr[i]) + float64(frequency[i])/40000
	}
	return mathExp
}

func Sigma(arr []int32) float64 {
	var sigma float64
	var array [40000]float64
	for i := 0; i < 40000; i++ {
		array[i] = float64(arr[i])
	}
	var avg = Average(array)
	for i := 0; i < 40000; i++ {
		sigma = math.Pow(avg-float64(arr[i]), 2) / 40000
	}
	sigma = math.Sqrt(sigma)
	return sigma
}

func Average(arr [40000]float64) float64 {
	var sum float64
	n := 40000
	for i := 0; i < n; i++ {
		sum += arr[i]
	}
	avg := sum / (float64(n))
	return avg
}

func Reverse(numbers []int32) []int32 {
	for i := 0; i < len(numbers)/2; i++ {
		j := len(numbers) - i - 1
		numbers[i], numbers[j] = numbers[j], numbers[i]
	}
	return numbers
}
