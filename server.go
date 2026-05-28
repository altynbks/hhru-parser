package main

import (
	"encoding/csv"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>HH Parser</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600&family=Space+Grotesk:wght@500;700&display=swap" rel="stylesheet">
<style>
*{box-sizing:border-box;margin:0;padding:0}
:root{
  --bg:#0d0d12;
  --s1:#13131f;
  --s2:#1a1a2e;
  --border:#252538;
  --border2:#2e2e48;
  --acc:#e63f6a;
  --acc2:#7c5cfc;
  --acc3:#00cfb4;
  --text:#f0f0fa;
  --muted:#7070a0;
  --muted2:#4a4a6a;
  --green:#22d97b;
  --yellow:#f5c542;
}
body{background:var(--bg);color:var(--text);font-family:'Inter',sans-serif;font-size:14px;min-height:100vh}

/* ── TOP BAR ── */
.topbar{
  background:var(--s1);
  border-bottom:1px solid var(--border);
  padding:0 40px;
  height:56px;
  display:flex;align-items:center;gap:20px;
  position:sticky;top:0;z-index:100;
}
.logo{font-family:'Space Grotesk',sans-serif;font-size:18px;font-weight:700;letter-spacing:-0.5px}
.logo em{color:var(--acc);font-style:normal}
.badge{font-size:10px;background:var(--border);color:var(--muted);padding:2px 8px;border-radius:20px;text-transform:uppercase;letter-spacing:.8px}
.topbar-right{margin-left:auto;display:flex;align-items:center;gap:12px;font-size:12px;color:var(--muted)}
.dot{width:7px;height:7px;border-radius:50%;background:var(--green);box-shadow:0 0 8px var(--green);flex-shrink:0}

/* ── HERO ── */
.hero{
  padding:48px 40px 0;
  max-width:1200px;
  margin:0 auto;
}
.hero-title{
  font-family:'Space Grotesk',sans-serif;
  font-size:42px;font-weight:700;
  line-height:1.15;
  letter-spacing:-1.5px;
  margin-bottom:10px;
}
.hero-title span{color:var(--acc)}
.hero-sub{font-size:15px;color:var(--muted);margin-bottom:36px}

/* ── SEARCH PANEL ── */
.search-panel{
  background:var(--s1);
  border:1px solid var(--border);
  border-radius:16px;
  padding:24px;
  margin-bottom:40px;
}
.search-main{display:flex;gap:10px;margin-bottom:14px}
.input-wrap{position:relative;flex:1}
.input-wrap svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);color:var(--muted);width:16px;height:16px;stroke:currentColor;fill:none;stroke-width:2}
.search-main input{
  width:100%;
  background:var(--bg);
  border:1px solid var(--border);
  border-radius:10px;
  color:var(--text);
  font-family:'Inter',sans-serif;
  font-size:15px;
  padding:12px 14px 12px 42px;
  outline:none;
  transition:border-color .2s;
}
.search-main input:focus{border-color:var(--acc)}
.search-main input::placeholder{color:var(--muted2)}
.btn-search{
  background:var(--acc);
  color:#fff;
  border:none;
  border-radius:10px;
  font-family:'Space Grotesk',sans-serif;
  font-weight:700;
  font-size:13px;
  padding:0 28px;
  cursor:pointer;
  white-space:nowrap;
  transition:opacity .2s,transform .1s;
  letter-spacing:.3px;
}
.btn-search:hover{opacity:.88}
.btn-search:active{transform:scale(.97)}
.filters{display:flex;gap:10px;flex-wrap:wrap}
select{
  background:var(--bg);
  border:1px solid var(--border);
  border-radius:8px;
  color:var(--text);
  font-family:'Inter',sans-serif;
  font-size:13px;
  padding:8px 12px;
  outline:none;
  cursor:pointer;
  transition:border-color .2s;
  appearance:none;
  background-image:url("data:image/svg+xml,%3Csvg width='10' height='6' viewBox='0 0 10 6' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M1 1l4 4 4-4' stroke='%237070a0' stroke-width='1.5' stroke-linecap='round'/%3E%3C/svg%3E");
  background-repeat:no-repeat;
  background-position:right 10px center;
  padding-right:28px;
}
select:focus{border-color:var(--acc2)}
select option{background:var(--s1)}

/* ── STATS ROW ── */
.stats-row{
  display:flex;gap:16px;
  margin-bottom:28px;
  flex-wrap:wrap;
}
.stat-card{
  background:var(--s1);
  border:1px solid var(--border);
  border-radius:12px;
  padding:14px 20px;
  min-width:140px;
}
.stat-label{font-size:11px;color:var(--muted);text-transform:uppercase;letter-spacing:.8px;margin-bottom:4px}
.stat-value{font-family:'Space Grotesk',sans-serif;font-size:26px;font-weight:700;color:var(--text)}
.stat-value.acc{color:var(--acc)}
.stat-value.green{color:var(--green)}
.stat-value.purple{color:var(--acc2)}

/* ── GRID ── */
.grid{
  display:grid;
  grid-template-columns:repeat(auto-fill,minmax(340px,1fr));
  gap:14px;
  margin-bottom:60px;
}

/* ── VACANCY CARD ── */
.card{
  background:var(--s1);
  border:1px solid var(--border);
  border-radius:14px;
  padding:20px;
  text-decoration:none;
  color:inherit;
  display:flex;
  flex-direction:column;
  gap:12px;
  transition:border-color .2s,box-shadow .2s,transform .15s;
  position:relative;
  overflow:hidden;
}
.card::after{
  content:'';
  position:absolute;
  inset:0;
  border-radius:14px;
  opacity:0;
  background:linear-gradient(135deg,rgba(230,63,106,.04),rgba(124,92,252,.04));
  transition:opacity .2s;
}
.card:hover{
  border-color:var(--border2);
  box-shadow:0 4px 24px rgba(0,0,0,.4);
  transform:translateY(-2px);
}
.card:hover::after{opacity:1}
.card-head{display:flex;justify-content:space-between;align-items:flex-start;gap:10px}
.card-title{
  font-size:15px;
  font-weight:600;
  color:var(--text);
  line-height:1.45;
  letter-spacing:-.2px;
}
.salary-block{text-align:right;flex-shrink:0}
.salary-value{
  font-family:'Space Grotesk',sans-serif;
  font-weight:700;
  font-size:14px;
  color:var(--green);
  white-space:nowrap;
}
.salary-note{font-size:10px;color:var(--muted);margin-top:1px}
.salary-none{font-size:12px;color:var(--muted2);font-style:italic}

/* salary bar */
.sal-bar{height:3px;border-radius:2px;background:var(--border);margin-top:4px;overflow:hidden;min-width:80px}
.sal-bar-fill{height:100%;border-radius:2px;background:linear-gradient(90deg,var(--acc3),var(--green))}

.chips{display:flex;flex-wrap:wrap;gap:6px}
.chip{
  font-size:11px;
  padding:3px 10px;
  border-radius:20px;
  border:1px solid var(--border);
  color:var(--muted);
  background:var(--bg);
  white-space:nowrap;
}
.chip.employer{color:var(--text);border-color:var(--border2)}
.chip.remote{border-color:#00cfb422;color:var(--acc3)}
.chip.exp{border-color:#7c5cfc33;color:#a78bfa}
.chip.full{border-color:#22d97b22;color:var(--green)}

.snippet{
  font-size:12px;
  color:var(--muted);
  line-height:1.65;
  display:-webkit-box;
  -webkit-line-clamp:2;
  -webkit-box-orient:vertical;
  overflow:hidden;
}
.snippet em{color:var(--text);font-style:normal}

.card-foot{
  display:flex;justify-content:space-between;align-items:center;
  border-top:1px solid var(--border);
  padding-top:10px;
  font-size:11px;
  color:var(--muted);
}
.card-foot .arrow{color:var(--acc2);font-size:12px;font-weight:600}

/* ── EMPTY ── */
.empty{
  text-align:center;padding:100px 20px;
  grid-column:1/-1;
}
.empty-icon{font-size:56px;margin-bottom:16px;opacity:.3}
.empty p{font-size:15px;color:var(--muted)}

/* ── ERROR ── */
.error-box{
  background:rgba(230,63,106,.08);
  border:1px solid rgba(230,63,106,.3);
  border-radius:12px;
  padding:14px 18px;
  color:var(--acc);
  font-size:13px;
  margin-bottom:24px;
  display:flex;align-items:center;gap:10px;
}

/* ── LOADING ── */
.spinner{
  display:none;
  width:18px;height:18px;
  border:2px solid var(--border);
  border-top-color:var(--acc);
  border-radius:50%;
  animation:spin .7s linear infinite;
}
@keyframes spin{to{transform:rotate(360deg)}}
form.loading .spinner{display:block}
form.loading .btn-search{opacity:.5;pointer-events:none}

/* ── EXPORT BUTTON ── */
.export-row{display:flex;align-items:center;justify-content:space-between;margin-bottom:20px;flex-wrap:wrap;gap:10px}
.btn-export{
  display:inline-flex;align-items:center;gap:8px;
  background:transparent;
  border:1px solid var(--border2);
  border-radius:8px;
  color:var(--muted);
  font-family:'Inter',sans-serif;
  font-size:12px;
  padding:7px 16px;
  cursor:pointer;
  text-decoration:none;
  transition:border-color .2s,color .2s,background .2s;
}
.btn-export:hover{border-color:var(--acc3);color:var(--acc3);background:rgba(0,207,180,.06)}
.btn-export svg{width:14px;height:14px;stroke:currentColor;fill:none;stroke-width:2;flex-shrink:0}

/* ── RESPONSIVE ── */
@media(max-width:680px){
  .topbar,.hero{padding-left:20px;padding-right:20px}
  .hero-title{font-size:28px}
  .grid{grid-template-columns:1fr}
  .search-main{flex-direction:column}
  .btn-search{padding:12px}
  .stats-row{gap:10px}
}
</style>
</head>
<body>

<div class="topbar">
  <div class="logo">hh<em>.</em>parser</div>
  <span class="badge">hh.ru API</span>
  <div class="topbar-right">
    <div class="dot"></div>
    <span>API активен</span>
  </div>
</div>

<div class="hero">
  <h1 class="hero-title">Поиск<br>вакансий <span>без лишнего</span></h1>
  <p class="hero-sub">Парсер hh.ru — быстро, чисто, с фильтрами</p>

  <div class="search-panel">
    <form method="GET" action="/" id="searchForm">
      <div class="search-main">
        <div class="input-wrap">
          <svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="m16.5 16.5 4 4"/></svg>
          <input type="text" name="q" id="q" placeholder="golang, python, devops, аналитик…" value="{{.Query}}" autocomplete="off" autofocus>
        </div>
        <button type="submit" class="btn-search">
          <span class="btn-text">Найти →</span>
          <div class="spinner"></div>
        </button>
      </div>
      <div class="filters">
        <select name="area">
          <option value="40" {{if eq .Area "40"}}selected{{end}}>📍 Казахстан</option>
          <option value="160" {{if eq .Area "160"}}selected{{end}}>📍 Алматы</option>
          <option value="1" {{if eq .Area "1"}}selected{{end}}>📍 Москва</option>
          <option value="2" {{if eq .Area "2"}}selected{{end}}>📍 СПб</option>
          <option value="0" {{if eq .Area "0"}}selected{{end}}>🌍 Весь мир</option>
        </select>
        <select name="exp">
          <option value="">Любой опыт</option>
          <option value="noExperience" {{if eq .Experience "noExperience"}}selected{{end}}>Без опыта</option>
          <option value="between1And3" {{if eq .Experience "between1And3"}}selected{{end}}>1–3 года</option>
          <option value="between3And6" {{if eq .Experience "between3And6"}}selected{{end}}>3–6 лет</option>
          <option value="moreThan6" {{if eq .Experience "moreThan6"}}selected{{end}}>Более 6 лет</option>
        </select>
        <select name="emp">
          <option value="">Любая занятость</option>
          <option value="full" {{if eq .Employment "full"}}selected{{end}}>Полная</option>
          <option value="part" {{if eq .Employment "part"}}selected{{end}}>Частичная</option>
          <option value="project" {{if eq .Employment "project"}}selected{{end}}>Проект</option>
        </select>
        <select name="limit">
          <option value="20" {{if eq .Limit "20"}}selected{{end}}>20 вакансий</option>
          <option value="50" {{if eq .Limit "50"}}selected{{end}}>50 вакансий</option>
          <option value="100" {{if eq .Limit "100"}}selected{{end}}>100 вакансий</option>
          <option value="200" {{if eq .Limit "200"}}selected{{end}}>200 вакансий</option>
          <option value="500" {{if eq .Limit "500"}}selected{{end}}>500 вакансий</option>
        </select>
      </div>
    </form>
  </div>

  {{if .Error}}
  <div class="error-box">
    <span>⚠</span> {{.Error}}
  </div>
  {{end}}

  {{if .Searched}}
  <div class="export-row">
    <div class="stats-row" style="margin-bottom:0">
      <div class="stat-card">
        <div class="stat-label">Найдено на hh.ru</div>
        <div class="stat-value acc">{{.Found}}</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">Показано</div>
        <div class="stat-value">{{len .Vacancies}}</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">С зарплатой</div>
        <div class="stat-value green">{{.WithSalary}}</div>
      </div>
      {{if .AvgSalary}}
      <div class="stat-card">
        <div class="stat-label">Средняя з/п</div>
        <div class="stat-value purple">{{.AvgSalary}}</div>
      </div>
      {{end}}
    </div>
    {{if .Vacancies}}
    <a class="btn-export" href="{{.ExportURL}}" download>
      <svg viewBox="0 0 24 24"><path d="M12 3v13M7 11l5 5 5-5"/><path d="M5 21h14"/></svg>
      Скачать CSV ({{len .Vacancies}})
    </a>
    {{end}}
  </div>

  <div class="grid">
    {{if .Vacancies}}
    {{range .Vacancies}}
    <a class="card" href="{{.AlternateURL}}" target="_blank" rel="noopener">
      <div class="card-head">
        <div class="card-title">{{.Title}}</div>
        {{if .Salary}}
          {{$sal := salaryStr .Salary}}
          {{if $sal}}
          <div class="salary-block">
            <div class="salary-value">{{$sal}}</div>
            {{if .Salary.Gross}}<div class="salary-note">до вычета</div>{{end}}
            <div class="sal-bar"><div class="sal-bar-fill" style="width:{{salaryPct .Salary}}%"></div></div>
          </div>
          {{else}}
          <div class="salary-none">не указана</div>
          {{end}}
        {{else}}
          <div class="salary-none">не указана</div>
        {{end}}
      </div>

      <div class="chips">
        {{if .Employer.Name}}<span class="chip employer">{{.Employer.Name}}</span>{{end}}
        {{if .Area.Name}}<span class="chip">{{.Area.Name}}</span>{{end}}
        {{if .Experience.Name}}<span class="chip exp">{{.Experience.Name}}</span>{{end}}
        {{if .Schedule.Name}}
          {{if eq .Schedule.ID "remote"}}
            <span class="chip remote">Удалёнка</span>
          {{else}}
            <span class="chip">{{.Schedule.Name}}</span>
          {{end}}
        {{end}}
        {{if eq .Employment.ID "full"}}<span class="chip full">Полная</span>{{end}}
      </div>

      {{if .Snippet.Requirement}}
      <div class="snippet">{{snippet .Snippet.Requirement}}</div>
      {{end}}

      <div class="card-foot">
        <span>{{.PublishedAt | formatDate}}</span>
        <span class="arrow">открыть ↗</span>
      </div>
    </a>
    {{end}}
    {{else}}
    <div class="empty">
      <div class="empty-icon">◎</div>
      <p>По запросу <strong>{{.Query}}</strong> ничего не найдено</p>
    </div>
    {{end}}
  </div>
  {{end}}
</div>

<script>
document.getElementById('searchForm').addEventListener('submit', function(){
  this.classList.add('loading');
});
</script>
</body>
</html>`

type templateData struct {
	Query      string
	Area       string
	Experience string
	Employment string
	Limit      string
	Vacancies  []Vacancy
	Found      int
	WithSalary int
	AvgSalary  string
	Searched   bool
	Error      string
	ExportURL  string
}

func salaryStr(s *Salary) string {
	if s == nil {
		return ""
	}
	from, to := 0, 0
	if s.From != nil {
		from = *s.From
	}
	if s.To != nil {
		to = *s.To
	}
	cur := s.Currency
	switch {
	case from > 0 && to > 0:
		return fmt.Sprintf("%s – %s %s", fmtNum(from), fmtNum(to), cur)
	case from > 0:
		return fmt.Sprintf("от %s %s", fmtNum(from), cur)
	case to > 0:
		return fmt.Sprintf("до %s %s", fmtNum(to), cur)
	}
	return ""
}

// salaryPct возвращает ширину бара (0–100) относительно 1 000 000
func salaryPct(s *Salary) int {
	if s == nil {
		return 0
	}
	val := 0
	if s.From != nil {
		val = *s.From
	} else if s.To != nil {
		val = *s.To
	}
	if val <= 0 {
		return 0
	}
	pct := val * 100 / 1_000_000
	if pct > 100 {
		pct = 100
	}
	if pct < 4 {
		pct = 4
	}
	return pct
}

func fmtNum(n int) string {
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, 0xc2, 0xa0) // неразрывный пробел
		}
		out = append(out, byte(c))
	}
	return string(out)
}

func formatDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func stripTags(s string) template.HTML {
	var buf strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			buf.WriteRune(r)
		}
	}
	return template.HTML(buf.String())
}

func computeStats(vacs []Vacancy) (withSalary int, avgSalary string) {
	total, count := 0, 0
	for _, v := range vacs {
		if v.Salary == nil {
			continue
		}
		withSalary++
		mid := 0
		if v.Salary.From != nil && v.Salary.To != nil {
			mid = (*v.Salary.From + *v.Salary.To) / 2
		} else if v.Salary.From != nil {
			mid = *v.Salary.From
		} else if v.Salary.To != nil {
			mid = *v.Salary.To
		}
		if mid > 0 && v.Salary.Currency == "KZT" || v.Salary.Currency == "RUR" {
			total += mid
			count++
		}
	}
	if count > 0 {
		avg := total / count
		cur := "KZT"
		if vacs[0].Salary != nil {
			cur = vacs[0].Salary.Currency
		}
		avgSalary = fmtNum(avg) + " " + cur
	}
	return
}

func StartServer(token string, addr string) error {
	funcMap := template.FuncMap{
		"salaryStr":  salaryStr,
		"salaryPct":  salaryPct,
		"formatDate": formatDate,
		"snippet":    stripTags,
	}

	tmpl, err := template.New("index").Funcs(funcMap).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("ошибка шаблона: %w", err)
	}

	// ── /export — скачать результаты как CSV ──────────────────────
	http.HandleFunc("/export", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		query := q.Get("q")
		if query == "" {
			http.Error(w, "параметр q обязателен", http.StatusBadRequest)
			return
		}

		area := q.Get("area")
		if area == "" {
			area = "40"
		}
		limit := 500
		if l := q.Get("limit"); l != "" {
			fmt.Sscan(l, &limit)
		}

		params := SearchParams{
			Query:      query,
			Area:       area,
			Experience: q.Get("exp"),
			Employment: q.Get("emp"),
			PerPage:    100,
		}

		vacs, _, err := FetchAllVacancies(token, params, limit)
		if err != nil {
			http.Error(w, "ошибка получения данных: "+err.Error(), http.StatusInternalServerError)
			return
		}

		filename := fmt.Sprintf("hh_%s_%s.csv", sanitizeFilename(query), time.Now().Format("2006-01-02"))
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

		// BOM для корректного открытия в Excel
		w.Write([]byte{0xEF, 0xBB, 0xBF})

		cw := csv.NewWriter(w)
		cw.Write([]string{
			"Название", "Работодатель", "Зарплата от", "Зарплата до",
			"Валюта", "Город", "Опыт", "Занятость", "График",
			"Дата публикации", "Ссылка",
		})

		for _, v := range vacs {
			salFrom, salTo, currency := "", "", ""
			if v.Salary != nil {
				if v.Salary.From != nil {
					salFrom = fmt.Sprintf("%d", *v.Salary.From)
				}
				if v.Salary.To != nil {
					salTo = fmt.Sprintf("%d", *v.Salary.To)
				}
				currency = v.Salary.Currency
			}
			cw.Write([]string{
				v.Title,
				v.Employer.Name,
				salFrom,
				salTo,
				currency,
				v.Area.Name,
				v.Experience.Name,
				v.Employment.Name,
				v.Schedule.Name,
				formatDate(v.PublishedAt),
				v.AlternateURL,
			})
		}

		cw.Flush()
		if err := cw.Error(); err != nil {
			fmt.Printf("ошибка записи CSV: %v\n", err)
		}
	})

	// ── / — основная страница ─────────────────────────────────────
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		data := templateData{
			Query:      q.Get("q"),
			Area:       q.Get("area"),
			Experience: q.Get("exp"),
			Employment: q.Get("emp"),
			Limit:      q.Get("limit"),
		}
		if data.Area == "" {
			data.Area = "40"
		}
		if data.Limit == "" {
			data.Limit = "20"
		}

		if data.Query != "" {
			data.Searched = true
			limit := 20
			fmt.Sscan(data.Limit, &limit)

			params := SearchParams{
				Query:      data.Query,
				Area:       data.Area,
				Experience: data.Experience,
				Employment: data.Employment,
				PerPage:    100,
			}

			vacs, found, err := FetchAllVacancies(token, params, limit)
			if err != nil {
				data.Error = err.Error()
			} else {
				data.Vacancies = vacs
				data.Found = found
				data.WithSalary, data.AvgSalary = computeStats(vacs)

				// Строим URL для кнопки экспорта с теми же параметрами
				data.ExportURL = fmt.Sprintf(
					"/export?q=%s&area=%s&exp=%s&emp=%s&limit=%s",
					data.Query, data.Area, data.Experience, data.Employment, data.Limit,
				)
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	fmt.Printf("🚀 Сервер запущен: http://%s\n", addr)
	return http.ListenAndServe(addr, nil)
}

// sanitizeFilename убирает из строки символы, небезопасные для имён файлов
func sanitizeFilename(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' {
			b.WriteRune('_')
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	res := b.String()
	if len(res) > 40 {
		res = res[:40]
	}
	if res == "" {
		res = "vacancies"
	}
	return res
}
