package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
)

type Result struct {
	Text string
}

func main() {
	http.HandleFunc("/", handler)
	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handler(w http.ResponseWriter, r *http.Request) {

	// фіксований варіант (як у Flutter)
	grinderPower := 20.0
	polisherKv := 0.21
	sawTg := 1.55

	// спрощена логіка (як у мобільному)
	shrNominal := 4*grinderPower + 2*14 + 4*42 + 36 + 20 + 40 + 2*32 + 20
	shrPavg := shrNominal * 0.2
	shrQavg := shrPavg * 1.1

	shrPp := 1.25 * shrPavg
	shrQp := shrQavg
	shrSp := math.Sqrt(shrPp*shrPp + shrQp*shrQp)

	workshopPp := 0.7 * (3 * shrPavg)
	workshopQp := 0.7 * (3 * shrQavg)
	workshopSp := math.Sqrt(workshopPp*workshopPp + workshopQp*workshopQp)

	result := fmt.Sprintf(`ШР:

Pp = %.2f кВт
Qp = %.2f квар
Sp = %.2f кВА

Цех:

Pp = %.2f кВт
Qp = %.2f квар
Sp = %.2f кВА`,
		shrPp, shrQp, shrSp,
		workshopPp, workshopQp, workshopSp)

	t := template.Must(template.New("p").Parse(page))
	t.Execute(w, Result{Text: result})
}

var page = `<!DOCTYPE html>
<html lang="uk">
<head>
<meta charset="UTF-8">
<title>Практична робота №6</title>
<style>
body{font-family:Arial;background:#f4f7fb;margin:0}
.wrap{max-width:800px;margin:40px auto}
.card{background:#fff;padding:20px;border-radius:20px}
pre{white-space:pre-wrap}
</style>
</head>
<body>
<div class="wrap">
<div class="card">
<h2>Розрахунок електричних навантажень</h2>
<pre>{{.Text}}</pre>
</div>
</div>
</body>
</html>`
