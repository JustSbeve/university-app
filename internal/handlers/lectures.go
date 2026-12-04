package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"university-app/internal/models"
)

var lectSlots = []int{1, 2, 3, 4, 5, 6}

// lecturesList показывает расписание всем вошедшим пользователям.
func (a *App) lecturesList(w http.ResponseWriter, r *http.Request) {
	list, err := a.Lectures.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	u := a.currentUser(r)
	a.render(w, r, "lectures", map[string]any{
		"Lectures": list,
		"IsAdmin":  u != nil && u.Role == "admin",
	})
}

func (a *App) lectureForm(w http.ResponseWriter, r *http.Request) {
	classrooms, err := a.Classrooms.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var l models.Lecture
	data := map[string]any{"Classrooms": classrooms, "Slots": lectSlots, "L": &l}

	if r.Method == http.MethodPost {
		l.ClassroomID, _ = strconv.ParseInt(r.FormValue("classroom_id"), 10, 64)
		l.Subject = strings.TrimSpace(r.FormValue("subject"))
		l.Teacher = strings.TrimSpace(r.FormValue("teacher"))
		l.Date = r.FormValue("date")
		l.LectNumber, _ = strconv.Atoi(r.FormValue("lect_number"))

		msg := ""
		_, dateErr := time.Parse("2006-01-02", l.Date)
		switch {
		case l.ClassroomID == 0:
			msg = "Выберите аудиторию"
		case l.Subject == "" || l.Teacher == "":
			msg = "Заполните предмет и преподавателя"
		case dateErr != nil:
			msg = "Укажите корректную дату"
		case l.LectNumber < 1 || l.LectNumber > 6:
			msg = "Номер пары должен быть от 1 до 6"
		}

		if msg == "" {
			err := a.Lectures.Create(&l)
			if err == nil {
				http.Redirect(w, r, "/lectures", http.StatusSeeOther)
				return
			}
			// UNIQUE (аудитория + дата + номер пары) или несуществующая аудитория
			msg = "В этой аудитории в это время уже есть лекция"
		}
		data["Error"] = msg
	}

	a.render(w, r, "lecture_form", data)
}

func (a *App) lectureDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/lectures", http.StatusSeeOther)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err == nil {
		if err := a.Lectures.Delete(id); err != nil && !errors.Is(err, models.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/lectures", http.StatusSeeOther)
}
