package task2

import (
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

const (
	pageHeader = `<!DOCTYPE HTML>
	<html>
	<head>
	<title>Завдання 2</title>
	<style>
		.error{
			color:#FF0000;
		}
	</style>
	</head>`
	pageBody = `<body>
	<h1>Завдання зі зрізом</h1>
	<h3>Варіант 8(24-16=8)</h3>
	<form action="/" method="GET">
	<p>GET-запит</p>
	<label for="a">Введіть розмір масиву (n):</label>
	<input type="number" name="n" value="2" min="2"><br/>
	<input type="submit" value="Відправити">
	</form>
	<form action="/" method="POST">
	<p>POST-запит</p>
	<label for="a">Введіть розмір масиву (n):</label>
	<input type="number" name="n" value="2" min="2"><br/>
	<input type="submit" value="Відправити">
	</form>
	</body>
	</html>`
)

type Solution string

var HttpSolution2 Solution = "Завдання 2"

func (s Solution) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rand.Seed(time.Now().UnixNano())
	fmt.Fprint(w, pageHeader, pageBody)
	if r.Method == "POST" {
		err := r.ParseForm()
		post := r.PostForm
		if err != nil {
			fmt.Fprint(w, err)
			return
		}
		n := post.Get("n")
		n1, _ := strconv.ParseInt(n, 10, 32)
		fmt.Fprint(w, "</br>")
		fmt.Fprint(w, "Дані POST-запиту</br>")
		fmt.Fprint(w, "Змінна n:"+n+"</br>")
		fmt.Fprint(w, "Відповідь POST-запиту</br>")
		res := randSlice(int(n1))
		fmt.Fprint(w, res)
		fmt.Fprint(w, "</br>Сума від'ємних елеметів: ")
		minusSuma(res, w)
		fmt.Fprint(w, "</br>Добуток елеметів: ")
		dobutok(res, w)

	}
	if r.Method == "GET" {
		n := r.FormValue("n")
		if n == "" {
			return
		}
		n1, _ := strconv.ParseInt(n, 10, 32)
		fmt.Fprint(w, "</br>")
		fmt.Fprint(w, "Дані GET-запиту</br>")
		fmt.Fprint(w, "Змінна n:"+n+"</br>")
		fmt.Fprint(w, "Відповідь GET-запиту</br>")
		res := randSlice(int(n1))
		fmt.Fprint(w, res)
		fmt.Fprint(w, "</br>Сума від'ємних елеметів: ")
		minusSuma(res, w)
		fmt.Fprint(w, "</br>Добуток елеметів: ")
		dobutok(res, w)

	}
}
func randSlice(n int) []float64 {
	res := make([]float64, n)
	for i := range res {
		res[i] = -100.0 + (math.Floor(rand.Float64()*1000)/1000)*(150.0+100.0)
	}
	return res
}
func minusSuma(sl []float64, w http.ResponseWriter) {
	var sum float64
	for i := 0; i < len(sl); i++ {
		if sl[i] < 0 {
			sum += sl[i]
		}
	}
	if sum == 0 {
		fmt.Fprint(w, "Зріз містить лише додатні значення")
	} else {
		fmt.Fprint(w, sum)
	}
}
func dobutok(sl []float64, w http.ResponseWriter) {
	var dob float64 = 1
	for i := 0; i < len(sl); i++ {
		dob *= sl[i]
	}
	fmt.Fprint(w, dob)
}
