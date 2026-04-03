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
	Pc     string
	Sigma  string
	Price  string
	Result string
	Error  string
}

func parseFloat(v string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(v), ",", "."), 64)
}

func erfApprox(mean, sigma float64) float64 {
	a := mean - (mean * 0.05)
	b := mean + (mean * 0.05)
	n := 1000
	dx := (b - a) / float64(n)
	sum := 0.0

	for i := 0; i < n; i++ {
		x := a + float64(i)*dx
		fx := (1 / (sigma * math.Sqrt(2*math.Pi))) *
			math.Exp(-math.Pow((x-mean), 2)/(2*math.Pow(sigma, 2)))
		sum += fx * dx
	}
	return math.Round(sum*100) / 100
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			Pc:    "5",
			Sigma: "1",
			Price: "2",
		}

		if r.Method == http.MethodPost {
			r.ParseForm()
			data.Pc = r.FormValue("pc")
			data.Sigma = r.FormValue("sigma")
			data.Price = r.FormValue("price")

			pc, err := parseFloat(data.Pc)
			if err != nil {
				data.Error = "Некоректне Pc"
			} else {
				sigma, err := parseFloat(data.Sigma)
				if err != nil {
					data.Error = "Некоректне σ"
				} else {
					price, err := parseFloat(data.Price)
					if err != nil {
						data.Error = "Некоректне B"
					} else {
						deltaW := erfApprox(pc, sigma)
						W1 := pc * 24 * deltaW
						W2 := pc * 24 * (1 - deltaW)

						profit := W1 * price
						penalty := W2 * price
						net := profit - penalty

						data.Result = fmt.Sprintf(`δW = %.2f
W1 = %.2f МВт·год
W2 = %.2f МВт·год
Прибуток = %.2f тис. грн
Штраф = %.2f тис. грн
Чистий прибуток = %.2f тис. грн`,
							deltaW, W1, W2, profit, penalty, net)
					}
				}
			}
		}

		t := template.Must(template.New("page").Parse(page))
		t.Execute(w, data)
	})

	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

var page = `<!DOCTYPE html>
<html lang="uk">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Практична робота №3</title>
</head>
<body>
<h2>Розрахунок прибутку СЕС</h2>
<form method="post">
<input name="pc" placeholder="Pc" value="{{.Pc}}">
<input name="sigma" placeholder="σ" value="{{.Sigma}}">
<input name="price" placeholder="B" value="{{.Price}}">
<button type="submit">Розрахувати</button>
</form>
<pre>{{.Result}}</pre>
<p style="color:red">{{.Error}}</p>
</body>
</html>`
