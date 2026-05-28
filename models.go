package main

// Salary — диапазон зарплаты
type Salary struct {
	From     *int   `json:"from"`
	To       *int   `json:"to"`
	Currency string `json:"currency"`
	Gross    bool   `json:"gross"` // true = до вычета налогов
}

// Employer — работодатель
type Employer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"alternate_url"`
	Trusted bool   `json:"trusted"`
}

// Area — регион
type Area struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Experience — требуемый опыт
type Experience struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Employment — тип занятости (полная/частичная/проект и т.д.)
type Employment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Schedule — график (удалёнка, офис и т.д.)
type Schedule struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Snippet — краткое описание из поиска
type Snippet struct {
	Requirement    string `json:"requirement"`
	Responsibility string `json:"responsibility"`
}

// Vacancy — полная карточка вакансии
type Vacancy struct {
	ID           string     `json:"id"`
	Title        string     `json:"name"`
	Salary       *Salary    `json:"salary"`
	AlternateURL string     `json:"alternate_url"`
	Employer     Employer   `json:"employer"`
	Area         Area       `json:"area"`
	Experience   Experience `json:"experience"`
	Employment   Employment `json:"employment"`
	Schedule     Schedule   `json:"schedule"`
	Snippet      Snippet    `json:"snippet"`
	PublishedAt  string     `json:"published_at"`
}

// HHResponse — ответ API со списком вакансий
type HHResponse struct {
	Items   []Vacancy `json:"items"`
	Found   int       `json:"found"`
	Pages   int       `json:"pages"`
	Page    int       `json:"page"`
	PerPage int       `json:"per_page"`
}

// SearchParams — параметры поиска
type SearchParams struct {
	Query      string
	Area       string // код региона, 40 = Казахстан, 1 = Москва, 0 = весь мир
	Experience string // noExperience, between1And3, between3And6, moreThan6
	Employment string // full, part, project, volunteer, probation
	PerPage    int    // макс 100
}
