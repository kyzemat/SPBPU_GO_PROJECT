package main

import (
	"log"
	"net/http"

	"gameplatform/config"
	"gameplatform/games"
	"gameplatform/handlers"
)

func main() {
	err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Подключение к PostgreSQL успешно!")

	config.InitSessions()

	if err := games.Load("games.txt"); err != nil {
		log.Fatal("Не удалось загрузить games.txt:", err)
	}

	mux := http.NewServeMux()

	mux.Handle(
		"/frontend/",
		http.StripPrefix(
			"/frontend/",
			http.FileServer(http.Dir("../frontend")),
		),
	)

	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/roll", handlers.RollHandler)
	mux.HandleFunc("/roulette", handlers.RouletteHandler)
	mux.HandleFunc("/register", handlers.RegisterHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)
	mux.HandleFunc("/select-game", handlers.SelectGameHandler)

	handler := config.SessionManager.LoadAndSave(mux)

	log.Println("Server started: http://localhost:8080")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
