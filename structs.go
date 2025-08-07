package main

type Repository struct {
	Name        string `json:"name"`
	Private     bool   `json:"private"`
	URL         string `json:"html_url"`
	Description string `json:"description"`
}

type GiteaBody struct {
	Pass    string `json:"auth_password"`
	Token   string `json:"auth_token"`
	User    string `json:"auth_username"`
	Addr    string `json:"clone_addr"`
	Desc    string `json:"description"`
	Mirror  bool   `json:"mirror"`
	Name    string `json:"repo_name"`
	Private bool   `json:"private"`
	Service string `json:"service"`
	Owner   string `json:"repo_owner"`
}
