package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/dlclark/regexp2"
)

const DB_PATH = "./repos.db"
const GITHUB_URL = "https://api.github.com"

type Maestro struct {
	db     *sql.DB
	pool   chan Repository
	sucess chan Repository
	mu     sync.Mutex
}

func (m *Maestro) CreateDB() {

	if _, err := os.Stat(DB_PATH); os.IsNotExist(err) {
		fmt.Printf("- [!] FILE %s DO NOT EXISTS\n", DB_PATH)

		_, err := os.Create(DB_PATH)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func (m *Maestro) CreateTables() {
	_, err := m.db.Query("SELECT * FROM repos")

	if err != nil {
		fmt.Println("- [!] TABLE repos DO NOT EXIST")

		tx, _ := m.db.Begin()
		tx.Exec(`
			CREATE TABLE repos (
				name string,
				created_at timestamp,
				updated_at timestamp,
				path string
			);
		`)

		tx.Commit()
		fmt.Println("- [!] TABLE repos CREATED")
	}
}

func (m *Maestro) GetRemoteRepos(url string) []Repository {

	nextPattern := regexp2.MustCompile(`(?<=<)([\S]*)(?=>; rel="next")`, regexp2.DefaultUnmarshalOptions)
	pageRemaining := true
	repos := []Repository{}

	token := os.Getenv("GITHUB_TOKEN")

	if len(token) <= 0 {
		log.Fatal("- [*] GITHUB_TOKEN NOT FOUND")
	}

	for pageRemaining {

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			log.Println(err)
		}

		bearer := fmt.Sprintf("Bearer %s", token)

		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("Authorization", bearer)
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

		client := http.Client{}

		res, err := client.Do(req)

		if err != nil {
			log.Println(err)
		}

		var result []Repository
		buf, err := io.ReadAll(res.Body)

		if err != nil {
			fmt.Println("- [*] ERROR: reading the body", err)
			return []Repository{}
		}

		json.Unmarshal(buf, &result)
		repos = append(repos, result...)

		link := res.Header.Get("Link")

		res.Body.Close()

		pageRemaining = link != "" && strings.Contains(link, "rel=\"next\"")

		if pageRemaining {
			some, _ := nextPattern.FindStringMatch(link)
			url = some.String()
		}
	}

	return repos
}

func (m *Maestro) Start() {

	url := fmt.Sprintf("%s/user/repos?visibility=all&per_page=100", GITHUB_URL)
	repos := m.GetRemoteRepos(url)

	// this is fast because in most cases n is small
	for _, repo := range repos {
		m.mu.Lock()
		row, err := m.db.Query("SELECT name FROM repos WHERE name = ?", repo.Name)
		m.mu.Unlock()

		if err != nil {
			fmt.Println("ERRO", err)
			break
		}

		var name string

		row.Next()
		row.Scan(&name)
		row.Columns()
		row.Close()

		if name == "" {
			m.pool <- repo
		}
	}
	<-m.pool
}

func (m *Maestro) Insert() {
	for repo := range m.sucess {

		m.mu.Lock()
		_, err := m.db.Exec(`
			INSERT INTO repos(name, created_at, updated_at, path) 
			VALUES (?, DATETIME("now"), DATETIME("now"), ?)
		`, repo.Name, repo.URL)
		m.mu.Unlock()

		if err != nil {
			fmt.Println("- [*] ERROR: inserting", err)
			continue
		}
		fmt.Println("- [!] Inserted into the db: ", repo.Name)

	}

}

func NewMaestro() *Maestro {

	m := Maestro{pool: make(chan Repository), sucess: make(chan Repository), mu: sync.Mutex{}}

	m.CreateDB()
	sql, err := sql.Open("sqlite3", DB_PATH)

	if err != nil {
		log.Fatal(err)
	}
	m.db = sql
	m.CreateTables()

	for range 10 {
		go Job(m.pool, m.sucess)
	}

	go m.Insert()

	return &m
}

func Job(ch chan Repository, insert chan Repository) {
	// handle ENOT
	GITEA_TOKEN := os.Getenv("GITEA_TOKEN")
	GITEA_PASS := os.Getenv("GITEA_PASS")
	GITEA_USER := os.Getenv("GITEA_USER")
	GITEA_URL := os.Getenv("GITEA_URL")
	GITHUB_TOKEN := os.Getenv("GITHUB_TOKEN")

	url := fmt.Sprintf("%s/api/v1/repos/migrate?token=%s", GITEA_URL, GITEA_TOKEN)

	for repo := range ch {
		body := GiteaBody{
			Pass:    GITEA_PASS,
			Token:   GITHUB_TOKEN,
			User:    GITEA_USER,
			Addr:    repo.URL,
			Desc:    repo.Description,
			Mirror:  true,
			Name:    repo.Name,
			Private: repo.Private,
			Service: "github",
			Owner:   GITEA_USER,
		}
		fmt.Println("- [!] Migrating: ", repo.Name)

		payloadBuf := bytes.Buffer{}
		json.NewEncoder(&payloadBuf).Encode(body)

		res, err := http.Post(url, "application/json", &payloadBuf)

		if err != nil {
			fmt.Println("- [*] Error on POST", err)
			res.Body.Close()
			continue
		}

		if res.StatusCode == http.StatusCreated {
			fmt.Println("- [!] Migration:", repo.Name, "Sucessfull")
			insert <- repo
			// Already created
		} else if res.StatusCode == http.StatusConflict {
			fmt.Println("- [!] Migration:", repo.Name, "Failed", res.StatusCode)
			insert <- repo
		}

		res.Body.Close()
	}
}
