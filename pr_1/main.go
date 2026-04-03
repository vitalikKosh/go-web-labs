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
	ActiveTab   string
	Task1Result string
	Task2Result string
	Task1Error  string
	Task2Error  string
	Task1       map[string]string
	Task2       map[string]string
}

func parseFloat(value string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(value), ",", "."), 64)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			ActiveTab: "task1",
			Task1: map[string]string{"h":"3.7","c":"50.6","s":"4.00","n":"1.10","o":"8.00","w":"13.0","a":"19.6"},
			Task2: map[string]string{"h":"11.2","c":"85.5","s":"2.5","o":"0.8","q":"40.4","w":"2.0","a":"0.15","v":"333.3"},
		}
		if r.Method == http.MethodPost {
			r.ParseForm()
			data.ActiveTab = r.FormValue("tab")
			if data.ActiveTab == "task2" {
				for _, k := range []string{"h","c","s","o","q","w","a","v"} {
					data.Task2[k] = r.FormValue(k)
				}
				data.Task2Result, data.Task2Error = calcTask2(data.Task2)
			} else {
				data.ActiveTab = "task1"
				for _, k := range []string{"h","c","s","n","o","w","a"} {
					data.Task1[k] = r.FormValue(k)
				}
				data.Task1Result, data.Task1Error = calcTask1(data.Task1)
			}
		}
		t := template.Must(template.New("p").Parse(page))
		t.Execute(w, data)
	})
	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func calcTask1(in map[string]string) (string, string) {
	hp, err := parseFloat(in["h"]); if err != nil { return "", "Некоректне Hр" }
	cp, err := parseFloat(in["c"]); if err != nil { return "", "Некоректне Cр" }
	sp, err := parseFloat(in["s"]); if err != nil { return "", "Некоректне Sр" }
	np, err := parseFloat(in["n"]); if err != nil { return "", "Некоректне Nр" }
	op, err := parseFloat(in["o"]); if err != nil { return "", "Некоректне Oр" }
	wp, err := parseFloat(in["w"]); if err != nil { return "", "Некоректне Wр" }
	ap, err := parseFloat(in["a"]); if err != nil { return "", "Некоректне Aр" }
	if 100-wp <= 0 || 100-wp-ap <= 0 { return "", "Помилка: некоректні W та A." }
	krs := 100 / (100 - wp)
	krg := 100 / (100 - wp - ap)
	qrnKj := 339*cp + 1030*hp - 108.8*(op-sp) - 25*wp
	qrnMj := qrnKj / 1000
	qdnMj := (qrnKj + 0.025*wp) * 100 / (100 - wp) / 1000
	qdafMj := (qrnKj + 0.025*wp) * 100 / (100 - wp - ap) / 1000
	return fmt.Sprintf("Коефіцієнт переходу до сухої маси: %.2f\nКоефіцієнт переходу до горючої маси: %.2f\n\nСуха маса:\nHс = %.2f %%\nCс = %.2f %%\nSс = %.2f %%\nNс = %.3f %%\nOс = %.2f %%\nAс = %.2f %%\n\nГорюча маса:\nHг = %.2f %%\nCг = %.2f %%\nSг = %.2f %%\nNг = %.3f %%\nOг = %.2f %%\n\nНижча теплота згоряння:\nQрн = %.4f МДж/кг\nQсн = %.4f МДж/кг\nQгн = %.4f МДж/кг",
		krs, krg,
		hp*krs, cp*krs, sp*krs, np*krs, op*krs, ap*krs,
		hp*krg, cp*krg, sp*krg, np*krg, op*krg,
		qrnMj, qdnMj, qdafMj), ""
}

func calcTask2(in map[string]string) (string, string) {
	hg, err := parseFloat(in["h"]); if err != nil { return "", "Некоректне Hг" }
	cg, err := parseFloat(in["c"]); if err != nil { return "", "Некоректне Cг" }
	sg, err := parseFloat(in["s"]); if err != nil { return "", "Некоректне Sг" }
	og, err := parseFloat(in["o"]); if err != nil { return "", "Некоректне Oг" }
	qdaf, err := parseFloat(in["q"]); if err != nil { return "", "Некоректне Qi_daf" }
	wr, err := parseFloat(in["w"]); if err != nil { return "", "Некоректне Wр" }
	ad, err := parseFloat(in["a"]); if err != nil { return "", "Некоректне Aд" }
	vg, err := parseFloat(in["v"]); if err != nil { return "", "Некоректне Vг" }
	factor := (100 - wr - ad) / 100
	ar := ad * (100 - wr) / 100
	return fmt.Sprintf("Коефіцієнт переходу до робочої маси: %.4f\n\nРобоча маса мазуту:\nHр = %.2f %%\nCр = %.2f %%\nSр = %.2f %%\nOр = %.2f %%\nAр = %.2f %%\nVр = %.2f мг/кг\n\nНижча теплота згоряння на робочу масу:\nQрі = %.2f МДж/кг",
		factor, hg*factor, cg*factor, sg*factor, og*factor, ar, vg*(100-wr)/100, qdaf*(100-wr-ar)/100-0.025*wr), ""
}

var page = `<!DOCTYPE html><html lang="uk"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>Практична робота №1</title><style>
body{font-family:Arial,sans-serif;background:#f4f7fb;margin:0;color:#1f2937} .wrap{max-width:980px;margin:0 auto;padding:24px 16px 40px}
.hero{background:linear-gradient(135deg,#0f766e,#14b8a6);color:#fff;padding:24px;border-radius:24px;margin-bottom:18px}
.tabs{display:flex;gap:10px;margin-bottom:18px;flex-wrap:wrap}.tab{padding:12px 18px;border-radius:14px;background:#fff;border:1px solid #dbe3ee;color:#111;text-decoration:none;font-weight:700}.active{background:#0f766e;color:#fff;border-color:#0f766e}
.card{background:#fff;border-radius:22px;padding:20px;box-shadow:0 10px 25px rgba(16,24,40,.06)} .grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}.field{display:flex;flex-direction:column;gap:7px}.field input{padding:14px;border-radius:14px;border:1px solid #dbe3ee}
.actions{display:flex;gap:10px;flex-wrap:wrap;margin-top:18px} button{border:none;cursor:pointer;padding:13px 18px;border-radius:14px;font-weight:700}.primary{background:#0f766e;color:#fff}.secondary{background:#eef2f7}.result{margin-top:18px;background:#f8fafc;border:1px solid #dbe3ee;border-radius:18px;padding:18px}pre{margin:0;white-space:pre-wrap;font-family:inherit;line-height:1.55}.error{margin-top:18px;background:#fef2f2;border:1px solid #fecaca;color:#991b1b;border-radius:18px;padding:14px 16px;font-weight:700}
@media (max-width:700px){.grid{grid-template-columns:1fr}}
</style></head><body><div class="wrap"><div class="hero"><h1>Практична робота №1</h1><p>Веб-застосунок на Go для двох калькуляторів.</p></div>
<div class="tabs"><a class="tab {{if eq .ActiveTab "task1"}}active{{end}}" href="/?tab=task1">Завдання 1</a><a class="tab {{if eq .ActiveTab "task2"}}active{{end}}" href="/?tab=task2">Завдання 2</a></div>
{{if eq .ActiveTab "task2"}}<div class="card"><h2>Завдання 2</h2><form method="post"><input type="hidden" name="tab" value="task2"><div class="grid">
<div class="field"><label>Hг</label><input name="h" value="{{index .Task2 "h"}}"></div><div class="field"><label>Cг</label><input name="c" value="{{index .Task2 "c"}}"></div>
<div class="field"><label>Sг</label><input name="s" value="{{index .Task2 "s"}}"></div><div class="field"><label>Oг</label><input name="o" value="{{index .Task2 "o"}}"></div>
<div class="field"><label>Qi_daf</label><input name="q" value="{{index .Task2 "q"}}"></div><div class="field"><label>Wр</label><input name="w" value="{{index .Task2 "w"}}"></div>
<div class="field"><label>Aд</label><input name="a" value="{{index .Task2 "a"}}"></div><div class="field"><label>Vг</label><input name="v" value="{{index .Task2 "v"}}"></div></div>
<div class="actions"><button class="primary" type="submit">Розрахувати</button><button class="secondary" type="button" onclick="fill2()">Контрольний приклад</button></div></form>
{{if .Task2Error}}<div class="error">{{.Task2Error}}</div>{{end}}<div class="result"><pre>{{if .Task2Result}}{{.Task2Result}}{{else}}Введіть значення та натисніть «Розрахувати».{{end}}</pre></div></div>
{{else}}<div class="card"><h2>Завдання 1</h2><form method="post"><input type="hidden" name="tab" value="task1"><div class="grid">
<div class="field"><label>Hр</label><input name="h" value="{{index .Task1 "h"}}"></div><div class="field"><label>Cр</label><input name="c" value="{{index .Task1 "c"}}"></div>
<div class="field"><label>Sр</label><input name="s" value="{{index .Task1 "s"}}"></div><div class="field"><label>Nр</label><input name="n" value="{{index .Task1 "n"}}"></div>
<div class="field"><label>Oр</label><input name="o" value="{{index .Task1 "o"}}"></div><div class="field"><label>Wр</label><input name="w" value="{{index .Task1 "w"}}"></div>
<div class="field"><label>Aр</label><input name="a" value="{{index .Task1 "a"}}"></div></div>
<div class="actions"><button class="primary" type="submit">Розрахувати</button><button class="secondary" type="button" onclick="fillVar1()">Варіант 1</button><button class="secondary" type="button" onclick="fill1()">Контрольний приклад</button></div></form>
{{if .Task1Error}}<div class="error">{{.Task1Error}}</div>{{end}}<div class="result"><pre>{{if .Task1Result}}{{.Task1Result}}{{else}}Введіть значення та натисніть «Розрахувати».{{end}}</pre></div></div>{{end}}
</div><script>
function fillVar1(){document.querySelector('input[name="h"]').value='3.7';document.querySelector('input[name="c"]').value='50.6';document.querySelector('input[name="s"]').value='4.00';document.querySelector('input[name="n"]').value='1.10';document.querySelector('input[name="o"]').value='8.00';document.querySelector('input[name="w"]').value='13.0';document.querySelector('input[name="a"]').value='19.6';}
function fill1(){document.querySelector('input[name="h"]').value='1.9';document.querySelector('input[name="c"]').value='21.1';document.querySelector('input[name="s"]').value='2.60';document.querySelector('input[name="n"]').value='0.20';document.querySelector('input[name="o"]').value='7.10';document.querySelector('input[name="w"]').value='53.0';document.querySelector('input[name="a"]').value='14.1';}
function fill2(){document.querySelector('input[name="h"]').value='11.2';document.querySelector('input[name="c"]').value='85.5';document.querySelector('input[name="s"]').value='2.5';document.querySelector('input[name="o"]').value='0.8';document.querySelector('input[name="q"]').value='40.4';document.querySelector('input[name="w"]').value='2.0';document.querySelector('input[name="a"]').value='0.15';document.querySelector('input[name="v"]').value='333.3';}
</script></body></html>`
