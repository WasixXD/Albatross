package main

type Repository struct {
	Name    string `json:"name"`
	Private bool   `json:"private"`
	URL     string `json:"html_url"`
}

type GitHubJSON struct {
	Incomplete bool         `json:"incomplete_results"`
	Items      []Repository `json:"items"`
	Total      int          `json:"total_count"`
}
