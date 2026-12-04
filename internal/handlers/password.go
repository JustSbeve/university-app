package handlers

import (
	"net/http"

	"university-app/internal/auth"
)

// password позволяет вошедшему пользователю сменить пароль.
func (a *App) password(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		a.render(w, r, "password", nil)
		return
	}

	u := a.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	oldPass := r.FormValue("old")
	newPass := r.FormValue("new")
	repeat := r.FormValue("repeat")

	fail := func(msg string) {
		a.render(w, r, "password", map[string]any{"Error": msg})
	}

	switch {
	case !auth.CheckPassword(u.PasswordHash, oldPass):
		fail("Текущий пароль указан неверно")
		return
	case len(newPass) < 6:
		fail("Новый пароль должен быть не короче 6 символов")
		return
	case newPass != repeat:
		fail("Новые пароли не совпадают")
		return
	}

	hash, err := auth.HashPassword(newPass)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.Users.UpdatePassword(u.ID, hash); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.render(w, r, "password", map[string]any{"Ok": "Пароль изменён"})
}
