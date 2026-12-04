package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"university-app/internal/models"
)

var classroomTypes = []string{"лекционная", "компьютерная", "лаборатория"}

func validClassroomType(t string) bool {
	for _, x := range classroomTypes {
		if x == t {
			return true
		}
	}
	return false
}

func (a *App) classroomsList(w http.ResponseWriter, r *http.Request) {
	list, err := a.Classrooms.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.render(w, r, "classrooms", map[string]any{"Classrooms": list})
}

// classroomForm обслуживает и создание (/new), и редактирование (/edit?id=N).
func (a *App) classroomForm(w http.ResponseWriter, r *http.Request) {
	var c models.Classroom
	editing := false

	if idStr := r.URL.Query().Get("id"); idStr != "" {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		got, err := a.Classrooms.Get(id)
		if errors.Is(err, models.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		c = *got
		editing = true
	}

	data := map[string]any{"Editing": editing, "Types": classroomTypes, "C": &c}

	if r.Method == http.MethodPost {
		c.Number = strings.TrimSpace(r.FormValue("number"))
		c.Building = strings.TrimSpace(r.FormValue("building"))
		c.Type = r.FormValue("type")
		capacity, convErr := strconv.Atoi(r.FormValue("capacity"))
		c.Capacity = capacity

		msg := ""
		switch {
		case c.Number == "" || c.Building == "":
			msg = "Заполните номер и корпус"
		case convErr != nil || capacity <= 0:
			msg = "Вместимость должна быть положительным числом"
		case !validClassroomType(c.Type):
			msg = "Выберите тип аудитории"
		}

		if msg == "" {
			var err error
			if editing {
				err = a.Classrooms.Update(&c)
			} else {
				err = a.Classrooms.Create(&c)
			}
			if errors.Is(err, models.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			if err == nil {
				http.Redirect(w, r, "/admin/classrooms", http.StatusSeeOther)
				return
			}
			// чаще всего нарушение UNIQUE (корпус + номер)
			msg = "Такая аудитория уже есть в этом корпусе"
		}
		data["Error"] = msg
	}

	a.render(w, r, "classroom_form", data)
}

func (a *App) classroomDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin/classrooms", http.StatusSeeOther)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err == nil {
		if err := a.Classrooms.Delete(id); err != nil && !errors.Is(err, models.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/admin/classrooms", http.StatusSeeOther)
}
