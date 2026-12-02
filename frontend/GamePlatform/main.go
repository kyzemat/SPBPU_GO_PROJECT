package main

import (
	"html/template"
	"log"
	"net/http"

	"gameplatform/config"
	"gameplatform/handlers"
)

var templates = template.Must(
	template.ParseGlob("templates/*.html"),
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	err := templates.ExecuteTemplate(w, "index.html", getPageData(r))
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		log.Println(err)
	}
}

func getPageData(r *http.Request) map[string]interface{} {
	login := config.SessionManager.GetString(r.Context(), "login")

	return map[string]interface{}{
		"LoggedIn": login != "",
		"Login":    login,
	}
}

func rouletteHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "roulette.html", getPageData(r))
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		log.Println(err)
	}
}

func main() {
	err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Подключение к PostgreSQL успешно!")

	config.InitSessions()

	mux := http.NewServeMux()

	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/roulette", rouletteHandler)
	mux.HandleFunc("/register", handlers.RegisterHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)

	// Подключаем обработку сессий ко всем запросам.
	handler := config.SessionManager.LoadAndSave(mux)

	log.Println("Server started: http://localhost:8080")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
