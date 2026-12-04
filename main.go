package main

import (
	"log"

	"university-app/internal/db"
)

func main() {
	conn, err := db.Open("university.db")
	if err != nil {
		log.Fatal("не удалось открыть БД: ", err)
	}
	defer conn.Close()

	log.Println("бд сделана")
}
