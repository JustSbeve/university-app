package handlers

import (
	"errors"
	"net/http"
	"net/url"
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

	enrolled := map[int64]bool{}
	isStudent := u != nil && u.Role == "client" && u.StudentID.Valid
	if isStudent {
		enrolled, err = a.Lectures.EnrolledSet(u.StudentID.Int64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	a.render(w, r, "lectures", map[string]any{
		"Lectures":  list,
		"IsAdmin":   u != nil && u.Role == "admin",
		"IsStudent": isStudent,
		"Enrolled":  enrolled,
		"Notice":    r.URL.Query().Get("msg"),
		"NoticeErr": r.URL.Query().Get("err"),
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

func (a *App) lectureEnroll(w http.ResponseWriter, r *http.Request) {
	a.enrollAction(w, r, true)
}

func (a *App) lectureCancel(w http.ResponseWriter, r *http.Request) {
	a.enrollAction(w, r, false)
}

func (a *App) enrollAction(w http.ResponseWriter, r *http.Request, enroll bool) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/lectures", http.StatusSeeOther)
		return
	}
	u := a.currentUser(r)
	if u == nil || u.Role != "client" || !u.StudentID.Valid {
		a.forbidden(w, r)
		return
	}
	lectureID, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		http.Redirect(w, r, "/lectures", http.StatusSeeOther)
		return
	}

	redirect := func(key, text string) {
		http.Redirect(w, r, "/lectures?"+key+"="+url.QueryEscape(text), http.StatusSeeOther)
	}

	if !enroll {
		if err := a.Lectures.Cancel(lectureID, u.StudentID.Int64); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if r.FormValue("back") == "my" {
			http.Redirect(w, r, "/my", http.StatusSeeOther)
			return
		}
		redirect("msg", "Запись отменена")
		return
	}

	err = a.Lectures.Enroll(lectureID, u.StudentID.Int64)
	switch {
	case err == nil:
		redirect("msg", "Вы записаны на лекцию")
	case errors.Is(err, models.ErrAlreadyEnrolled),
		errors.Is(err, models.ErrLectureFull),
		errors.Is(err, models.ErrTimeConflict):
		redirect("err", err.Error())
	case errors.Is(err, models.ErrNotFound):
		redirect("err", "Лекция не найдена")
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// myLectures показывает расписание текущего студента.
func (a *App) myLectures(w http.ResponseWriter, r *http.Request) {
	u := a.currentUser(r)
	if u == nil || u.Role != "client" || !u.StudentID.Valid {
		a.forbidden(w, r)
		return
	}
	list, err := a.Lectures.ListForStudent(u.StudentID.Int64)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.render(w, r, "my", map[string]any{"Lectures": list})
}
