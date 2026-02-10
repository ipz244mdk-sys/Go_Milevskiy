package task1

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
)

const (
	pageHeader = `<!DOCTYPE HTML>
	<html>
	<head>
	<title>Завдання 1</title>
	<style>
		.error{
			color:#FF0000;
		}
	</style>
	</head>`
	pageBody = `<body>
	<h1>Вирішення квадратного рівняння</h1>
	<h2>Варіант 8(24-16=8)</h2>
	<h3>ax^2*bx+c=0</h3>
	<form action="/" method="GET">
	<p>GET-запит</p>
	<label for="a">Введіть a:</label>
	<input type="number" name="a" value="0"><br/>
	<label for="a">Введіть b:</label>
	<input type="number" name="b" value="0"><br/>
	<label for="a">Введіть c:</label>
	<input type="number" name="c" value="0"><br/>
	<input type="submit" value="Відправити">
	</form>
	<form action="/" method="POST">
	<p>POST-запит</p>
	<label for="a">Введіть a:</label>
	<input type="number" name="a" step="0.1" value="0"><br/>
	<label for="a">Введіть b:</label>
	<input type="number" name="b" step="0.1" value="0"><br/>
	<label for="a">Введіть c:</label>
	<input type="number" name="c" step="0.1" value="0"><br/>
	<input type="submit" value="Відправити">
	</form>
	</body>
	</html>`
)

type Solution string

var HttpSolution1 Solution = "Завдання 1"

func (s Solution) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, pageHeader, pageBody)
	if r.Method == "POST" {
		err := r.ParseForm()
		post := r.PostForm
		if err != nil {
			fmt.Fprint(w, err)
			return
		}
		a := post.Get("a")
		a1, _ := strconv.ParseInt(a, 10, 32)
		fmt.Fprint(w, "</br>")
		fmt.Fprint(w, "Дані POST-запиту</br>")
		fmt.Fprint(w, "Змінна а:"+a+"</br>")
		b := post.Get("b")
		b1, _ := strconv.ParseInt(b, 10, 32)
		fmt.Fprint(w, "Змінна b:"+b+"</br>")
		c := post.Get("c")
		c1, _ := strconv.ParseInt(c, 10, 32)
		fmt.Fprint(w, "Змінна c:"+c+"</br>")
		fmt.Fprint(w, "Відповідь POST-запиту</br>")
		quadraticEquation(int(a1), int(b1), int(c1), w)
	}
	if r.Method == "GET" {
		a := r.FormValue("a")
		b := r.FormValue("b")
		c := r.FormValue("c")
		if a == "" && b == "" && c == "" {
			return
		}
		a1, _ := strconv.ParseInt(a, 10, 32)
		b1, _ := strconv.ParseInt(a, 10, 32)
		c1, _ := strconv.ParseInt(a, 10, 32)
		fmt.Fprint(w, "</br>")
		fmt.Fprint(w, "Дані GET-запиту</br>")
		fmt.Fprint(w, "Змінна а:"+a+"</br>")
		fmt.Fprint(w, "Змінна b:"+b+"</br>")
		fmt.Fprint(w, "Змінна c:"+c+"</br>")
		fmt.Fprint(w, "Відповідь GET-запиту</br>")
		quadraticEquation(int(a1), int(b1), int(c1), w)
	}
}

func quadraticEquation(a int, b int, c int, w http.ResponseWriter) {
	D := b*b - 4*a*c
	fD := float64(D)
	if D > 0 {
		x1 := (float64(-b) + math.Sqrt(fD)) / float64(2*a)
		x2 := (float64(-b) - math.Sqrt(fD)) / float64(2*a)
		fmt.Fprint(w, "x1 = ")
		fmt.Fprint(w, x1)
		fmt.Fprint(w, "</br>")
		fmt.Fprint(w, "x2 = ")
		fmt.Fprint(w, x2)
		fmt.Fprint(w, "</br>")
	} else if D == 0 {
		x1 := (float64(-b)) / float64(2*a)
		fmt.Fprint(w, "x1 = ")
		fmt.Fprint(w, x1)
		fmt.Fprint(w, "</br>")
	} else {
		fmt.Fprint(w, "Коренів немає</br>")
	}
}
