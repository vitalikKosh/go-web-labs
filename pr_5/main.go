package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Data struct {
	Woc, Tboc, Zpera, Zperp string
	Result, Error string
}

func parse(v string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		data := Data{
			Woc: "0.01",
			Tboc: "45",
			Zpera: "23.6",
			Zperp: "17.6",
		}

		if r.Method == "POST" {
			r.ParseForm()
			data.Woc = r.FormValue("woc")
			data.Tboc = r.FormValue("tboc")
			data.Zpera = r.FormValue("zpera")
			data.Zperp = r.FormValue("zperp")

			woc, e1 := parse(data.Woc)
			tboc, e2 := parse(data.Tboc)
			zpera, e3 := parse(data.Zpera)
			zperp, e4 := parse(data.Zperp)

			if e1!=nil || e2!=nil || e3!=nil || e4!=nil || woc<=0 || tboc<=0 {
				data.Error = "Перевір введення даних"
			} else {
				kaoc := woc * tboc / 8760
				kpoc := 1.2 * 43 / 8760
				wdk := 2 * woc * (kaoc + kpoc)
				wdc := wdk + 0.02

				wneda := 0.01 * 45 / 1000 * 5.12 * 1000 * 6451
				wnedp := 4 * 5.12 * 6451
				zper := wneda*zpera + wnedp*zperp

				data.Result = fmt.Sprintf(`Коеф. аварійного простою: %.6f
Коеф. планового простою: %.6f

Частота відмов: %.6f
З урахуванням вимикача: %.4f

Аварійне недовідпущення: %.2f
Планове недовідпущення: %.2f

Збитки: %.2f грн`, kaoc, kpoc, wdk, wdc, wneda, wnedp, zper)
			}
		}

		t := template.Must(template.New("p").Parse(page))
		t.Execute(w, data)
	})

	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

var page = `<!DOCTYPE html>
<html lang="uk">
<head>
<meta charset="UTF-8">
<title>Lab5</title>
<style>
body{font-family:Arial;background:#f4f7fb}
.card{max-width:600px;margin:40px auto;padding:20px;background:#fff;border-radius:20px}
input{width:100%;padding:12px;margin:8px 0;border-radius:10px}
button{padding:12px;border:none;background:#4f46e5;color:#fff;border-radius:10px}
pre{white-space:pre-wrap}
</style>
</head>
<body>
<div class="card">
<h2>Надійність ЕПС</h2>
<form method="post">
<label>ωос</label><input name="woc" value="{{.Woc}}">
<label>tвос</label><input name="tboc" value="{{.Tboc}}">
<label>Zпер.а</label><input name="zpera" value="{{.Zpera}}">
<label>Zпер.п</label><input name="zperp" value="{{.Zperp}}">
<button>Розрахувати</button>
</form>
<p style="color:red">{{.Error}}</p>
<pre>{{.Result}}</pre>
</div>
</body>
</html>`
