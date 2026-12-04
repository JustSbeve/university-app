package handlers

import (
	"database/sql"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"university-app/internal/auth"
	"university-app/internal/models"
)

type App struct {
	Students   *models.StudentRepo
	Classrooms *models.ClassroomRepo
	Users      *models.UserRepo
	Sessions   *auth.Store
	pages      map[string]*template.Template
	Lectures   *models.LectureRepo
}

// New собирает приложение. tmplFS должен содержать папку templates/.
func New(conn *sql.DB, tmplFS fs.FS) (*App, error) {
	a := &App{
		Students:   &models.StudentRepo{DB: conn},
		Classrooms: &models.ClassroomRepo{DB: conn},
		Users:      &models.UserRepo{DB: conn},
		Sessions:   &auth.Store{DB: conn},
		pages:      make(map[string]*template.Template),
		Lectures:   &models.LectureRepo{DB: conn},
	}

	for _, name := range []string{"index", "login", "register", "admin", "forbidden", "classrooms", "classroom_form", "students", "student_form", "lectures", "lecture_form", "my", "password"} {
		t, err := template.ParseFS(tmplFS, "templates/layout.html", "templates/"+name+".html")
		if err != nil {
			return nil, err
		}
		a.pages[name] = t
	}
	return a, nil
}

// Routes возвращает маршрутизатор. staticFS должен содержать файлы статики в корне.
func (a *App) Routes(staticFS fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/login", a.login)
	mux.HandleFunc("/register", a.register)
	mux.HandleFunc("/logout", a.logout)
	mux.HandleFunc("/", a.index)
	mux.HandleFunc("/admin", a.requireAdmin(a.admin))
	mux.HandleFunc("/admin/classrooms", a.requireAdmin(a.classroomsList))
	mux.HandleFunc("/admin/classrooms/new", a.requireAdmin(a.classroomForm))
	mux.HandleFunc("/admin/classrooms/edit", a.requireAdmin(a.classroomForm))
	mux.HandleFunc("/admin/classrooms/delete", a.requireAdmin(a.classroomDelete))
	mux.HandleFunc("/admin/students", a.requireAdmin(a.studentsList))
	mux.HandleFunc("/admin/students/new", a.requireAdmin(a.studentForm))
	mux.HandleFunc("/admin/students/edit", a.requireAdmin(a.studentForm))
	mux.HandleFunc("/admin/students/delete", a.requireAdmin(a.studentDelete))
	mux.HandleFunc("/lectures", a.requireLogin(a.lecturesList))
	mux.HandleFunc("/admin/lectures/new", a.requireAdmin(a.lectureForm))
	mux.HandleFunc("/admin/lectures/delete", a.requireAdmin(a.lectureDelete))
	mux.HandleFunc("/lectures/enroll", a.requireLogin(a.lectureEnroll))
	mux.HandleFunc("/lectures/cancel", a.requireLogin(a.lectureCancel))
	mux.HandleFunc("/my", a.requireLogin(a.myLectures))
	mux.HandleFunc("/password", a.requireLogin(a.password))
	return mux
}

// render добавляет в данные текущего пользователя и выводит страницу.
func (a *App) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	t, ok := a.pages[page]
	if !ok {
		http.Error(w, "шаблон не найден", http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = map[string]any{}
	}
	data["User"] = a.currentUser(r)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("render:", err)
	}
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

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

	a.render(w, r, "index", map[string]any{
		"StudentsCount":   len(students),
		"ClassroomsCount": len(classrooms),
	})
}
