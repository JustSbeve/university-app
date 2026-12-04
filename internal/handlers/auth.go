package handlers

import (
	"net/http"
	"strings"
	"time"

	"university-app/internal/auth"
	"university-app/internal/models"
)

const (
	cookieName = "session"
	sessionTTL = 24 * time.Hour
)

// currentUser возвращает вошедшего пользователя или nil.
func (a *App) currentUser(r *http.Request) *models.User {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	id, err := a.Sessions.UserID(c.Value)
	if err != nil {
		return nil
	}
	u, err := a.Users.GetByID(id)
	if err != nil {
		return nil
	}
	return u
}

func (a *App) startSession(w http.ResponseWriter, userID int64) error {
	token, exp, err := a.Sessions.Create(userID, sessionTTL)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		a.render(w, r, "login", nil)
		return
	}

	login := strings.TrimSpace(r.FormValue("login"))
	password := r.FormValue("password")

	u, err := a.Users.GetByLogin(login)
	if err != nil || !auth.CheckPassword(u.PasswordHash, password) {
		a.render(w, r, "login", map[string]any{"Error": "Неверный логин или пароль", "Login": login})
		return
	}
	if err := a.startSession(w, u.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		a.render(w, r, "register", nil)
		return
	}

	form := map[string]any{
		"Login":     strings.TrimSpace(r.FormValue("login")),
		"FullName":  strings.TrimSpace(r.FormValue("full_name")),
		"GroupName": strings.TrimSpace(r.FormValue("group_name")),
		"Email":     strings.TrimSpace(r.FormValue("email")),
	}
	password := r.FormValue("password")

	fail := func(msg string) {
		form["Error"] = msg
		a.render(w, r, "register", form)
	}

	if form["Login"] == "" || form["FullName"] == "" || form["GroupName"] == "" || form["Email"] == "" {
		fail("Заполните все поля")
		return
	}
	if len(password) < 6 {
		fail("Пароль должен быть не короче 6 символов")
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s := &models.Student{
		FullName:  form["FullName"].(string),
		GroupName: form["GroupName"].(string),
		Email:     form["Email"].(string),
	}
	if err := a.Users.CreateClient(form["Login"].(string), hash, s); err != nil {
		// чаще всего нарушение UNIQUE по логину или email
		fail("Такой логин или email уже зарегистрирован")
		return
	}

	u, err := a.Users.GetByLogin(form["Login"].(string))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.startSession(w, u.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if c, err := r.Cookie(cookieName); err == nil {
		a.Sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
