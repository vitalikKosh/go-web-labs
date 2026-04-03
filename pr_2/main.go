package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type PageData struct {
	Coal   string
	Oil    string
	Gas    string
	Result string
	Error  string
}

func parseFloat(value string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(value), ",", "."), 64)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			Coal: "970232.74",
			Oil:  "79458.40",
			Gas:  "94085.82",
		}

		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			data.Coal = r.FormValue("coal")
			data.Oil = r.FormValue("oil")
			data.Gas = r.FormValue("gas")

			coal, err := parseFloat(data.Coal)
			if err != nil {
				data.Error = "Некоректне значення для вугілля"
			} else {
				oil, err := parseFloat(data.Oil)
				if err != nil {
					data.Error = "Некоректне значення для мазуту"
				} else {
					gas, err := parseFloat(data.Gas)
					if err != nil {
						data.Error = "Некоректне значення для газу"
					} else {
						_ = gas // у цій задачі тверді частинки для газу відсутні
						coalEmissionFactor := 150.0
						oilEmissionFactor := 0.57
						coalQ := 20.47
						oilQ := 39.48

						coalE := coalEmissionFactor * coal * coalQ / 1e6
						oilE := oilEmissionFactor * oil * oilQ / 1e6
						gasE := 0.0
						total := coalE + oilE + gasE

						data.Result = fmt.Sprintf(`Валовий викид при спалюванні вугілля: %.2f т
Валовий викид при спалюванні мазуту: %.2f т
Валовий викид при спалюванні природного газу: %.2f т

Сумарний валовий викид: %.2f т`, coalE, oilE, gasE, total)
					}
				}
			}
		}

		t := template.Must(template.New("page").Parse(pageHTML))
		_ = t.Execute(w, data)
	})

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

var pageHTML = `<!DOCTYPE html>
<html lang="uk">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Практична робота №2</title>
<style>
:root{
  --bg:#f4f7fb;
  --card:#ffffff;
  --text:#1f2937;
  --muted:#6b7280;
  --border:#dbe3ee;
  --accent:#2563eb;
  --accent2:#3b82f6;
}
*{box-sizing:border-box}
body{margin:0;font-family:Arial,sans-serif;background:var(--bg);color:var(--text)}
.wrapper{max-width:960px;margin:0 auto;padding:24px 16px 40px}
.hero{
  background:linear-gradient(135deg,var(--accent),var(--accent2));
  color:#fff;padding:24px;border-radius:24px;margin-bottom:18px
}
.hero h1{margin:0 0 8px;font-size:28px}
.hero p{margin:0;line-height:1.45}
.card{
  background:var(--card);
  border-radius:22px;
  padding:20px;
  box-shadow:0 10px 25px rgba(16,24,40,.06);
}
.grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
.field{display:flex;flex-direction:column;gap:7px}
.field label{font-size:14px;color:var(--muted);font-weight:700}
.field input{
  width:100%;padding:14px;border-radius:14px;border:1px solid var(--border);
  font-size:15px;outline:none
}
.field input:focus{border-color:var(--accent)}
.actions{margin-top:18px;display:flex;gap:10px;flex-wrap:wrap}
button{
  border:none;cursor:pointer;padding:13px 18px;border-radius:14px;
  font-size:15px;font-weight:700
}
.primary{background:var(--accent);color:#fff}
.secondary{background:#eef2ff;color:var(--text)}
.result{
  margin-top:18px;background:#f8fafc;border:1px solid var(--border);
  border-radius:18px;padding:18px
}
.result pre{margin:0;white-space:pre-wrap;font-family:inherit;line-height:1.55}
.error{
  margin-top:18px;background:#fef2f2;border:1px solid #fecaca;color:#991b1b;
  border-radius:18px;padding:14px 16px;font-weight:700
}
.note{margin-top:10px;color:var(--muted);font-size:14px}
@media (max-width:700px){.grid{grid-template-columns:1fr}}
</style>
</head>
<body>
<div class="wrapper">
  <div class="hero">
    <h1>Практична робота №2</h1>
    <p>Веб-застосунок на Go для розрахунку валових викидів твердих частинок при спалюванні вугілля, мазуту та природного газу.</p>
  </div>

  <div class="card">
    <h2>Розрахунок валових викидів</h2>
    <p class="note">За замовчуванням підставлено варіант №1. Для природного газу тверді частинки не утворюються.</p>
    <form method="post">
      <div class="grid">
        <div class="field">
          <label>Вугілля, т</label>
          <input name="coal" value="{{.Coal}}">
        </div>
        <div class="field">
          <label>Мазут, т</label>
          <input name="oil" value="{{.Oil}}">
        </div>
        <div class="field">
          <label>Природний газ, тис. м³</label>
          <input name="gas" value="{{.Gas}}">
        </div>
      </div>
      <div class="actions">
        <button class="primary" type="submit">Розрахувати</button>
        <button class="secondary" type="button" onclick="fillVariant1()">Варіант 1</button>
        <button class="secondary" type="button" onclick="fillControl()">Контрольний приклад</button>
      </div>
    </form>

    {{if .Error}}<div class="error">{{.Error}}</div>{{end}}
    <div class="result"><pre>{{if .Result}}{{.Result}}{{else}}Введіть значення та натисніть «Розрахувати».{{end}}</pre></div>
  </div>
</div>

<script>
function fillVariant1(){
  document.querySelector('input[name="coal"]').value='970232.74';
  document.querySelector('input[name="oil"]').value='79458.40';
  document.querySelector('input[name="gas"]').value='94085.82';
}
function fillControl(){
  document.querySelector('input[name="coal"]').value='1096363';
  document.querySelector('input[name="oil"]').value='70945';
  document.querySelector('input[name="gas"]').value='84762';
}
</script>
</body>
</html>`
