# hh.parser

> vacancy search & export tool for hh.ru, written in Go

---

## Quick start

```bash
go mod init hhparser
go run . -web -addr localhost:8080
```

Open **http://localhost:8080** in your browser.

### Token (optional)

Without a token the public API works fine (~500 req/day). With a token limits are higher.

Get one at https://dev.hh.ru → create app → copy `access_token`.

**Windows (PowerShell):**
```powershell
$env:HH_TOKEN="your_token"; go run . -web
```

**Linux / macOS:**
```bash
HH_TOKEN=your_token go run . -web
```

---

## Modes

### Web UI
```powershell
go run . -web -addr localhost:8080
```
Browser interface with search, filters, stats, and CSV download.

### CLI
```powershell
go run . -q "golang" -area 40 -limit 100
```
Prints results directly to the terminal.

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-web` | `false` | Start web server |
| `-addr` | `localhost:8080` | Server address |
| `-q` | `golang` | Search query |
| `-area` | `40` | Region code |
| `-exp` | _(any)_ | Experience level |
| `-emp` | _(any)_ | Employment type |
| `-limit` | `50` | Max vacancies to fetch |

---

## Region codes

| Code | Region |
|------|--------|
| `40` | Kazakhstan |
| `160` | Almaty |
| `1` | Moscow |
| `2` | Saint Petersburg |
| `0` | Worldwide |

---

## Filter values

**Experience (`-exp`):**
- `noExperience` — no experience required
- `between1And3` — 1–3 years
- `between3And6` — 3–6 years
- `moreThan6` — more than 6 years

**Employment (`-emp`):**
- `full` — full-time
- `part` — part-time
- `project` — project-based
- `volunteer` — volunteer

---

## CSV export

After a search, a **Download CSV** button appears next to the stats. Direct URL also works:

```
http://localhost:8080/export?q=golang&area=40&limit=200
```

CSV columns: title, employer, salary from/to, currency, city, experience, employment, schedule, published date, link.

The file includes a UTF-8 BOM so it opens correctly in Excel.

---

## Project structure

```
hhru-parser/
├── main.go      — entry point, CLI flags
├── client.go    — hh.ru API client, pagination
├── models.go    — data structs (Vacancy, Salary, …)
└── server.go    — web server, HTML template, /export
```

---

## How it works

```
Browser → localhost:8080
              │
              ▼
         server.go  (HTTP handler)
              │
              ▼
         client.go  (GET api.hh.ru/vacancies?...)
              │   pagination: page 0, 1, 2, …
              ▼
         []Vacancy  (models.go)
              │
         ┌────┴────┐
         ▼         ▼
    HTML template  /export → CSV
```

hh.ru hard limit is 2000 results per query (20 pages × 100). The parser stops earlier if `-limit` is set lower.

---

## Requirements

- Go 1.21+
- Internet access (api.hh.ru)
