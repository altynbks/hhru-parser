package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

const (
	baseURL    = "https://api.hh.ru/vacancies"
	maxPerPage = 100
	maxPages   = 20 // HH.ru отдаёт не более 2000 результатов (20 страниц × 100)
)

// FetchVacancies получает первую страницу вакансий (обратная совместимость)
func FetchVacancies(token string, query string) ([]Vacancy, error) {
	p := SearchParams{Query: query, Area: "40", PerPage: 20}
	result, err := fetchPage(token, p, 0)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

// FetchAllVacancies получает все страницы с учётом параметров поиска
func FetchAllVacancies(token string, params SearchParams, maxResults int) ([]Vacancy, int, error) {
	if params.PerPage <= 0 || params.PerPage > maxPerPage {
		params.PerPage = maxPerPage
	}
	if params.Area == "" {
		params.Area = "40"
	}

	var all []Vacancy

	// Получаем первую страницу, чтобы узнать общее количество
	first, err := fetchPage(token, params, 0)
	if err != nil {
		return nil, 0, err
	}
	all = append(all, first.Items...)
	total := first.Found

	// Сколько страниц нам нужно
	needed := first.Pages
	if maxResults > 0 {
		pagesForMax := (maxResults + params.PerPage - 1) / params.PerPage
		if pagesForMax < needed {
			needed = pagesForMax
		}
	}
	if needed > maxPages {
		needed = maxPages
	}

	// Получаем остальные страницы
	for page := 1; page < needed; page++ {
		resp, err := fetchPage(token, params, page)
		if err != nil {
			// Не фатальная ошибка — возвращаем то, что успели получить
			fmt.Printf("предупреждение: не удалось получить страницу %d: %v\n", page, err)
			break
		}
		all = append(all, resp.Items...)

		if maxResults > 0 && len(all) >= maxResults {
			all = all[:maxResults]
			break
		}
	}

	return all, total, nil
}

// fetchPage — внутренняя функция для запроса одной страницы
func fetchPage(token string, p SearchParams, page int) (*HHResponse, error) {
	params := url.Values{}
	params.Set("text", p.Query)
	params.Set("area", p.Area)
	params.Set("per_page", strconv.Itoa(p.PerPage))
	params.Set("page", strconv.Itoa(page))

	if p.Experience != "" {
		params.Set("experience", p.Experience)
	}
	if p.Employment != "" {
		params.Set("employment", p.Employment)
	}

	apiURL := baseURL + "?" + params.Encode()

	client := &http.Client{}
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "MyGoParser/1.0 (go-hhparser)")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка API: %s (код: %d)", resp.Status, resp.StatusCode)
	}

	var result HHResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	return &result, nil
}
