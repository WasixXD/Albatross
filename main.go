package main

import (
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	maestro := NewMaestro()

	maestro.Start()
}
