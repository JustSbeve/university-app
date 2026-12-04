package handlers

import "net/http"

// admin — заготовка панели управления, на шаге 8 тут будет CRUD.
func (a *App) admin(w http.ResponseWriter, r *http.Request) {
	students, err := a.Students.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	classrooms, err := a.Classrooms.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.render(w, r, "admin", map[string]any{
		"StudentsCount":   len(students),
		"ClassroomsCount": len(classrooms),
	})
}
