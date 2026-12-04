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

	repo := &models.ClassroomRepo{DB: conn}

	c := &models.Classroom{Number: "101", Building: "Главный", Capacity: 60, Type: "лекционная"}
	if err := repo.Create(c); err != nil {
		log.Fatal("create: ", err)
	}
	log.Println("создана аудитория, id =", c.ID)

	c.Capacity = 80
	if err := repo.Update(c); err != nil {
		log.Fatal("update: ", err)
	}

	list, err := repo.List()
	if err != nil {
		log.Fatal("list: ", err)
	}
	log.Printf("всего аудиторий: %d, первая: %+v", len(list), list[0])

	if err := repo.Delete(c.ID); err != nil {
		log.Fatal("delete: ", err)
	}
	log.Println("удалена, CRUD работает")
}
