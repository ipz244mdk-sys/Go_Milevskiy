package main

import (
	t1 "Lab7/task1"
	t2 "Lab7/task2"
	"net/http"
)

func main() {
	//Завдання 1(закоментувати 2 для роботи з 1)
	http.ListenAndServe("localhost:80", t1.HttpSolution1)
	//Завдання 2(закоментувати 1 для роботи з 2)
	http.ListenAndServe("localhost:80", t2.HttpSolution2)
}
