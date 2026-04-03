package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type PageData struct {
	Tab string

	Result1 string
	Result2 string
	Result3 string
	Error   string
}

func parse(v string) float64 {
	f, _ := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
	return f
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		tab := r.URL.Query().Get("tab")
		if tab == "" {
			tab = "1"
		}

		data := PageData{Tab: tab}

		if r.Method == "POST" {
			r.ParseForm()
			tab = r.FormValue("tab")
			data.Tab = tab

			switch tab {
			case "1":
				I := parse(r.FormValue("i"))
				t := parse(r.FormValue("t"))
				J := parse(r.FormValue("j"))
				S := I * math.Sqrt(t) / J
				data.Result1 = fmt.Sprintf("S = %.2f мм²", S)

			case "2":
				U := parse(r.FormValue("u"))
				Sk := parse(r.FormValue("sk"))
				Sn := parse(r.FormValue("sn"))

				X := (U*U)/Sk + (U*U)/(100*Sn)
				I := U / (math.Sqrt(3) * X)

				data.Result2 = fmt.Sprintf("Iкз = %.2f кА", I)

			case "3":
				U := parse(r.FormValue("u"))
				Z := 10.0
				I := U*1000/(math.Sqrt(3)*Z)
				data.Result3 = fmt.Sprintf("I = %.2f А", I)
			}
		}

		tmpl := template.Must(template.New("page").Parse(page))
		tmpl.Execute(w, data)
	})

	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

var page = `<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Lab4</title>
</head>
<body>

<h2>Lab 4</h2>

<a href="/?tab=1">Кабель</a> |
<a href="/?tab=2">Шини</a> |
<a href="/?tab=3">Підстанція</a>

<hr>

{{if eq .Tab "1"}}
<form method="post">
<input type="hidden" name="tab" value="1">
I <input name="i"><br>
t <input name="t"><br>
J <input name="j"><br>
<button>calc</button>
</form>
<pre>{{.Result1}}</pre>
{{end}}

{{if eq .Tab "2"}}
<form method="post">
<input type="hidden" name="tab" value="2">
U <input name="u"><br>
Sk <input name="sk"><br>
Sn <input name="sn"><br>
<button>calc</button>
</form>
<pre>{{.Result2}}</pre>
{{end}}

{{if eq .Tab "3"}}
<form method="post">
<input type="hidden" name="tab" value="3">
U <input name="u"><br>
<button>calc</button>
</form>
<pre>{{.Result3}}</pre>
{{end}}

</body>
</html>`
