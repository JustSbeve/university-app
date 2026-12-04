package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"university-app/internal/db"
	"university-app/internal/handlers"
)

//go:embed templates static
var content embed.FS

func main() {
	conn, err := db.Open("university.db")
	if err != nil {
		log.Fatal("не удалось открыть БД: ", err)
	}
	defer conn.Close()

	app, err := handlers.New(conn, content)
	if err != nil {
		log.Fatal("шаблоны: ", err)
	}

	staticFS, err := fs.Sub(content, "static")
	if err != nil {
		log.Fatal(err)
	}

	addr := ":8080"
	log.Println("сервер запущен: http://localhost" + addr)
	log.Fatal(http.ListenAndServe(addr, app.Routes(staticFS)))
}
