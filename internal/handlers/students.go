package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"university-app/internal/models"
)

func (a *App) studentsList(w http.ResponseWriter, r *http.Request) {
	list, err := a.Students.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.render(w, r, "students", map[string]any{"Students": list})
}

// studentForm обслуживает и создание (/new), и редактирование (/edit?id=N).
func (a *App) studentForm(w http.ResponseWriter, r *http.Request) {
	var s models.Student
	editing := false

	if idStr := r.URL.Query().Get("id"); idStr != "" {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		got, err := a.Students.Get(id)
		if errors.Is(err, models.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s = *got
		editing = true
	}

	data := map[string]any{"Editing": editing, "S": &s}

	if r.Method == http.MethodPost {
		s.FullName = strings.TrimSpace(r.FormValue("full_name"))
		s.GroupName = strings.TrimSpace(r.FormValue("group_name"))
		s.Email = strings.TrimSpace(r.FormValue("email"))

		msg := ""
		if s.FullName == "" || s.GroupName == "" || s.Email == "" {
			msg = "Заполните все поля"
		}

		if msg == "" {
			var err error
			if editing {
				err = a.Students.Update(&s)
			} else {
				err = a.Students.Create(&s)
			}
			if errors.Is(err, models.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			if err == nil {
				http.Redirect(w, r, "/admin/students", http.StatusSeeOther)
				return
			}
			// чаще всего нарушение UNIQUE по email
			msg = "Студент с таким email уже есть"
		}
		data["Error"] = msg
	}

	a.render(w, r, "student_form", data)
}

func (a *App) studentDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin/students", http.StatusSeeOther)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err == nil {
		if err := a.Students.Delete(id); err != nil && !errors.Is(err, models.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/admin/students", http.StatusSeeOther)
}
