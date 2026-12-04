package main

import (
	"log"

	"university-app/internal/db"
	"university-app/internal/models"
)

func main() {
	conn, err := db.Open("university.db")
	if err != nil {
		log.Fatal("не удалось открыть БД: ", err)
	}
	defer conn.Close()

	repo := &models.StudentRepo{DB: conn}

	s := &models.Student{FullName: "Иванов Иван Иванович", GroupName: "ЦИС-21", Email: "ivanov@example.com"}
	if err := repo.Create(s); err != nil {
		log.Fatal("create: ", err)
	}
	log.Println("создан студент, id =", s.ID)

	s.GroupName = "ЦИС-22"
	if err := repo.Update(s); err != nil {
		log.Fatal("update: ", err)
	}

	got, err := repo.Get(s.ID)
	if err != nil {
		log.Fatal("get: ", err)
	}
	log.Printf("получен: %+v", *got)

	list, err := repo.List()
	if err != nil {
		log.Fatal("list: ", err)
	}
	log.Println("всего студентов:", len(list))

	if err := repo.Delete(s.ID); err != nil {
		log.Fatal("delete: ", err)
	}
	log.Println("удалён, CRUD студентов работает")
}
