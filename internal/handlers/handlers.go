package handlers

import (
	"database/sql"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"university-app/internal/models"
)

type App struct {
	Students   *models.StudentRepo
	Classrooms *models.ClassroomRepo
	pages      map[string]*template.Template
}

// New собирает приложение. tmplFS должен содержать папку templates/.
func New(conn *sql.DB, tmplFS fs.FS) (*App, error) {
	a := &App{
		Students:   &models.StudentRepo{DB: conn},
		Classrooms: &models.ClassroomRepo{DB: conn},
		pages:      make(map[string]*template.Template),
	}

	// каждая страница парсится вместе с layout, чтобы блоки "content" не перекрывали друг друга
	for _, name := range []string{"index"} {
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
	mux.HandleFunc("/", a.index)
	return mux
}

func (a *App) render(w http.ResponseWriter, page string, data any) {
	t, ok := a.pages[page]
	if !ok {
		http.Error(w, "шаблон не найден", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("render:", err)
	}
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	// "/" совпадает со всеми путями, поэтому отсекаем лишнее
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

	a.render(w, "index", map[string]any{
		"StudentsCount":   len(students),
		"ClassroomsCount": len(classrooms),
	})
}
