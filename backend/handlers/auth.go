package handlers

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"gameplatform/config"

	"golang.org/x/crypto/bcrypt"
)

var authTemplates = template.Must(
	template.ParseGlob("../frontend/html/*.html"),
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		err := authTemplates.ExecuteTemplate(w, "register.html", nil)
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			log.Println(err)
		}
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	login := r.FormValue("login")
	password := r.FormValue("password")
	discord := r.FormValue("discord")

	if login == "" || password == "" || discord == "" {
		http.Error(w, "Заполните все поля", http.StatusBadRequest)
		return
	}

	if len(login) > 100 || len(discord) > 150 || len(password) > 72 {
		http.Error(w, "Превышена допустимая длина данных", http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		http.Error(w, "Ошибка обработки пароля", http.StatusInternalServerError)
		return
	}

	_, err = config.DB.Exec(
		context.Background(),
		`INSERT INTO users (login, password, discord, role)
		 VALUES ($1, $2, $3, $4)`,
		login,
		string(hashedPassword),
		discord,
		0,
	)

	if err != nil {
		log.Println("Ошибка регистрации:", err)
		http.Error(w, "Не удалось зарегистрировать пользователя. Возможно, логин или Discord уже заняты.", http.StatusConflict)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		err := authTemplates.ExecuteTemplate(w, "login.html", nil)
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			log.Println(err)
		}
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	login := r.FormValue("login")
	password := r.FormValue("password")

	if login == "" || password == "" {
		http.Error(w, "Заполните все поля", http.StatusBadRequest)
		return
	}

	var (
		userID       int
		passwordHash string
	)

	err := config.DB.QueryRow(
		context.Background(),
		`SELECT id, password FROM users WHERE login = $1`,
		login,
	).Scan(&userID, &passwordHash)

	if err != nil {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(passwordHash),
		[]byte(password),
	)

	if err != nil {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	// Обновляем токен сессии после успешного входа.
	if err := config.SessionManager.RenewToken(r.Context()); err != nil {
		http.Error(w, "Ошибка создания сессии", http.StatusInternalServerError)
		return
	}

	config.SessionManager.Put(r.Context(), "userID", userID)
	config.SessionManager.Put(r.Context(), "login", login)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	err := config.SessionManager.Destroy(r.Context())
	if err != nil {
		http.Error(w, "Ошибка выхода из аккаунта", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
