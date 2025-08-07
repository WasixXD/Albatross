package main

import "time"

type Repository struct {
	Name    string `json:"name"`
	Private bool   `json:"private"`
	URL     string `json:"html_url"`
}

type RepoRow struct {
	name       string
	created_at time.Duration
	updated_at time.Duration
	path       string
}
