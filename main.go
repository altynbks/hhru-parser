package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	webMode := flag.Bool("web", false, "Запустить веб-сервер")
	addr := flag.String("addr", "localhost:8080", "Адрес сервера")
	query := flag.String("q", "golang", "Поисковый запрос")
	area := flag.String("area", "40", "Код региона")
	exp := flag.String("exp", "", "Опыт")
	emp := flag.String("emp", "", "Занятость")
	limit := flag.Int("limit", 50, "Лимит вакансий")
	flag.Parse()

	token := os.Getenv("HH_TOKEN")

	if *webMode {
		if err := StartServer(token, *addr); err != nil {
			log.Fatal("Ошибка сервера:", err)
		}
		return
	}

	params := SearchParams{Query: *query, Area: *area, Experience: *exp, Employment: *emp, PerPage: 100}
	fmt.Printf("Ищем: %q регион: %s\n\n", params.Query, params.Area)
	vacs, found, err := FetchAllVacancies(token, params, *limit)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Найдено: %d | Показано: %d\n", found, len(vacs))
	fmt.Println(strings.Repeat("─", 60))
	for i, v := range vacs {
		printVacancy(i+1, v)
	}
}

func printVacancy(n int, v Vacancy) {
	sal := "не указана"
	if v.Salary != nil {
		if s := salaryStr(v.Salary); s != "" {
			sal = s
		}
	}
	fmt.Printf("%3d. %s\n     %s | %s\n     💰 %s\n     %s\n\n",
		n, v.Title, v.Employer.Name, v.Area.Name, sal, v.AlternateURL)
}
